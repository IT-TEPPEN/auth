package app

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ListAuthorizedAppsUsecase shows a person the apps that can act for them (GET
// /api/v3/authorized-apps, ADR-026 §5): those they allowed on the consent screen, and those with a
// refresh token of theirs that still works, which an administrator may have approved instead.
type ListAuthorizedAppsUsecase struct{ deps ListAuthorizedAppsDeps }

type ListAuthorizedAppsDeps struct {
	ConsentPort            ConsentPort
	SSOClientPort          SSOClientPort
	RefreshTokenRepository domain.RefreshTokenRepository
	SignInRepository       domain.SignInRepository
	// SignInIdle is REFRESH_TOKEN_LIMIT: a sign-in ends when unused for this long (ADR-027 §2).
	SignInIdle time.Duration
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ListAuthorizedAppsInput struct {
	Actor principal.Principal
}

type ListAuthorizedAppsOutput struct {
	Apps []AuthorizedApp // the last used first
}

type AuthorizedApp struct {
	ClientID string
	Name     string
	Approved bool // by an administrator
	Stopped  bool // by an administrator (ADR-026 §4)
	// Consented: the person allowed it on the consent screen.
	Consented bool
	Scopes    []string // sorted
	// LastUsedAt is when the app last got tokens; zero if it has no refresh token that works.
	LastUsedAt time.Time
}

func NewListAuthorizedAppsUsecase(deps ListAuthorizedAppsDeps) *ListAuthorizedAppsUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ListAuthorizedAppsUsecase{deps: deps}
}

func (u *ListAuthorizedAppsUsecase) Run(ctx context.Context, in ListAuthorizedAppsInput) (_ ListAuthorizedAppsOutput, err error) {
	defer derrors.Wrap(&err, "session.ListAuthorizedAppsUsecase.Run")
	if !in.Actor.IsUser() {
		return ListAuthorizedAppsOutput{}, ErrNotSignedIn
	}
	account, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ListAuthorizedAppsOutput{}, err
	}
	consents, err := u.deps.ConsentPort.GivenBy(ctx, account)
	if err != nil {
		return ListAuthorizedAppsOutput{}, err
	}
	tokens, err := u.usableTokens(ctx, account)
	if err != nil {
		return ListAuthorizedAppsOutput{}, err
	}
	clients := map[domain.ClientID]bool{}
	for id := range consents {
		clients[id] = true
	}
	for id := range tokens {
		clients[id] = true
	}
	var out ListAuthorizedAppsOutput
	for id := range clients {
		client, err := u.deps.SSOClientPort.Find(ctx, id)
		if err != nil {
			return ListAuthorizedAppsOutput{}, err
		}
		if client == nil {
			continue
		}
		scopes, consented := consents[id]
		app := AuthorizedApp{ClientID: id.String(), Name: client.Name, Approved: client.Approved, Stopped: client.Stopped, Consented: consented}
		names := scopeNames(scopes)
		for _, t := range tokens[id] {
			names = append(names, scopeNames(t.Grant().Scopes())...)
			if t.LastUsedAt().After(app.LastUsedAt) {
				app.LastUsedAt = t.LastUsedAt()
			}
		}
		slices.Sort(names)
		app.Scopes = slices.Compact(names)
		out.Apps = append(out.Apps, app)
	}
	slices.SortFunc(out.Apps, func(a, b AuthorizedApp) int {
		return cmp.Or(b.LastUsedAt.Compare(a.LastUsedAt), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ClientID, b.ClientID))
	})
	return out, nil
}

// usableTokens are the person's refresh tokens an app could use now, by client_id.
func (u *ListAuthorizedAppsUsecase) usableTokens(ctx context.Context, account domain.AccountID) (map[domain.ClientID][]*domain.RefreshToken, error) {
	tokens, err := u.deps.RefreshTokenRepository.ListUnstopped(ctx, account)
	if err != nil {
		return nil, err
	}
	now := u.deps.Now()
	signIns := map[domain.SignInID]*domain.SignIn{}
	usable := map[domain.ClientID][]*domain.RefreshToken{}
	for _, t := range tokens {
		grant := t.Grant()
		signIn, known := signIns[grant.SignIn()]
		if !known {
			if signIn, err = u.deps.SignInRepository.Find(ctx, grant.SignIn()); err != nil {
				return nil, err
			}
			signIns[grant.SignIn()] = signIn
		}
		if signIn == nil || !t.IsUsable(signIn, now, u.deps.SignInIdle) {
			continue
		}
		allowed, err := u.deps.SSOClientPort.MaySignIn(ctx, grant.Client(), account, grant.Scopes())
		if err != nil {
			return nil, err
		}
		if allowed {
			usable[grant.Client()] = append(usable[grant.Client()], t)
		}
	}
	return usable, nil
}

func scopeNames(scopes domain.ScopeSet) []string {
	var names []string
	for _, s := range scopes.Scopes() {
		names = append(names, s.String())
	}
	return names
}
