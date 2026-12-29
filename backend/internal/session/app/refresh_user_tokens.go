package app

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RefreshUserTokensUsecase: an app trades the person's refresh token for new tokens, and a new
// refresh token in its place (POST /oauth2/token, ADR-027 §7).
type RefreshUserTokensUsecase struct{ deps RefreshUserTokensDeps }

type RefreshUserTokensDeps struct {
	SSOClientPort                SSOClientPort
	RefreshTokenRepository       domain.RefreshTokenRepository
	IssuedAccessTokenRepository  domain.IssuedAccessTokenRepository
	SignInRepository             domain.SignInRepository
	SubjectReaderPort            SubjectReaderPort
	StandardAccessTokenCodecPort StandardAccessTokenCodecPort
	IDTokenSignerPort            IDTokenSignerPort
	AuditLogPort                 AuditLogPort
	// SignInIdle is REFRESH_TOKEN_LIMIT: a sign-in ends when unused for this long (ADR-027 §2).
	SignInIdle          time.Duration
	AccessTokenLifetime domain.AccessTokenLifetime
	// ResourceAudience is the auth app's own API (ADR-026 §6).
	ResourceAudience domain.ResourceAudience
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// RefreshUserTokensInput holds the parameters as the app sent them.
type RefreshUserTokensInput struct {
	ClientID     string
	ClientSecret string // "" for a public app
	RefreshToken string
	// Scope may narrow the scopes of the new tokens; "" keeps them (RFC 6749 §6).
	Scope string
}

type RefreshUserTokensOutput struct {
	AccessToken  string
	Token        domain.StandardAccessToken
	IDToken      string
	RefreshToken string
}

func NewRefreshUserTokensUsecase(deps RefreshUserTokensDeps) *RefreshUserTokensUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RefreshUserTokensUsecase{deps: deps}
}

// Run is ErrClientNotAuthenticated, ErrRefreshTokenInvalid, ErrRefreshTokenReused or ErrScopeNotGranted
// for a request it refuses. A reused token stops every refresh token of its sign-in, and is recorded
// (ADR-027 §5). The sign-in decides whether the token may be used, and how that uses the sign-in
// (SignIn.Refresh).
// An app that may no longer sign the person in gets ErrRefreshTokenInvalid (ADR-027 §5).
func (u *RefreshUserTokensUsecase) Run(ctx context.Context, in RefreshUserTokensInput) (_ RefreshUserTokensOutput, err error) {
	defer derrors.Wrap(&err, "session.RefreshUserTokensUsecase.Run")
	client, err := domain.NewClientID(in.ClientID)
	if err != nil {
		return RefreshUserTokensOutput{}, ErrClientNotAuthenticated
	}
	authenticated, err := u.deps.SSOClientPort.Authenticate(ctx, client, in.ClientSecret)
	switch {
	case err != nil:
		return RefreshUserTokensOutput{}, err
	case !authenticated:
		return RefreshUserTokensOutput{}, ErrClientNotAuthenticated
	}
	scopes, err := domain.ParseScopeSet(in.Scope)
	if err != nil {
		return RefreshUserTokensOutput{}, ErrScopeNotGranted
	}
	now := u.deps.Now()
	refreshed, err := u.rotate(ctx, client, in.RefreshToken, scopes, now)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	tokens, err := domain.NewUserTokens(refreshed.grant, refreshed.person, domain.UserTokenSettings{
		Audience: u.deps.ResourceAudience, Lifetime: u.deps.AccessTokenLifetime,
	}, id, now)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	issued, err := domain.NewIssuedAccessToken(tokens.Access(), refreshed.id, refreshed.grant)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	if err := u.deps.IssuedAccessTokenRepository.Create(ctx, issued); err != nil {
		return RefreshUserTokensOutput{}, err
	}
	accessToken, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, tokens.Access())
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	idToken, err := u.deps.IDTokenSignerPort.Sign(ctx, tokens.IDToken())
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	if err := u.deps.AuditLogPort.Record(ctx, userTokensIssued(tokens.Access(), grantRefreshToken)); err != nil {
		return RefreshUserTokensOutput{}, err
	}
	return RefreshUserTokensOutput{
		AccessToken: accessToken, Token: tokens.Access(), IDToken: idToken, RefreshToken: refreshed.token,
	}, nil
}

// refreshedGrant is what a refresh gives: the grant with the scopes asked for, its person as they are
// now, and the refresh token in place of the one presented.
type refreshedGrant struct {
	id     domain.RefreshTokenID
	grant  domain.AuthorizationGrant
	person domain.Subject
	token  string
}

// rotate replaces the refresh token. A request it refuses leaves the token as it was: were it
// replaced, the app, sending it again, would look like a thief and stop the other apps' tokens. A
// reused token stops every refresh token of its sign-in, and is recorded.
func (u *RefreshUserTokensUsecase) rotate(ctx context.Context, client domain.ClientID, presented string, scopes domain.ScopeSet, now time.Time) (refreshedGrant, error) {
	hash, err := domain.NewRefreshTokenHash(secret.Hash(presented))
	if presented == "" || err != nil {
		return refreshedGrant{}, ErrRefreshTokenInvalid
	}
	next, err := secret.RandomString(refreshTokenLength)
	if err != nil {
		return refreshedGrant{}, err
	}
	nextHash, err := domain.NewRefreshTokenHash(secret.Hash(next))
	if err != nil {
		return refreshedGrant{}, err
	}
	var (
		rotated   *domain.RefreshToken
		refreshed = refreshedGrant{token: next}
	)
	err = u.deps.RefreshTokenRepository.UpdateByHash(ctx, hash, func(ctx context.Context, t *domain.RefreshToken) error {
		rotated = t
		grant, err := t.Rotate(client, hash, nextHash, now)
		if err != nil {
			return err
		}
		err = u.deps.SignInRepository.Update(ctx, grant.SignIn(), func(_ context.Context, s *domain.SignIn) error {
			return s.Refresh(grant, now, u.deps.SignInIdle)
		})
		if errors.Is(err, domain.ErrSignInNotFound) {
			return ErrRefreshTokenInvalid
		}
		if err != nil {
			return err
		}
		if refreshed.person, err = u.stillAllowed(ctx, grant); err != nil {
			return err
		}
		refreshed.id = t.ID()
		refreshed.grant, err = grant.Narrowed(scopes)
		return err
	})
	if errors.Is(err, ErrRefreshTokenReused) {
		if err := u.deps.RefreshTokenRepository.StopAllOf(ctx, rotated.Grant().SignIn(), now); err != nil {
			return refreshedGrant{}, err
		}
		if err := u.deps.AuditLogPort.Record(ctx, refreshTokenReused(rotated, client)); err != nil {
			return refreshedGrant{}, err
		}
	}
	if err != nil {
		return refreshedGrant{}, err
	}
	return refreshed, nil
}

// stillAllowed returns the person, or ErrRefreshTokenInvalid if the app may no longer sign them in,
// or the account is gone or deactivated.
func (u *RefreshUserTokensUsecase) stillAllowed(ctx context.Context, grant domain.AuthorizationGrant) (domain.Subject, error) {
	allowed, err := u.deps.SSOClientPort.MaySignIn(ctx, grant.Client(), grant.Account(), grant.Scopes(), grant.APIScopes())
	switch {
	case err != nil:
		return domain.Subject{}, err
	case !allowed:
		return domain.Subject{}, ErrRefreshTokenInvalid
	}
	person, err := u.deps.SubjectReaderPort.Subject(ctx, grant.Account())
	switch {
	case err != nil:
		return domain.Subject{}, err
	case person == nil || person.Deactivated:
		return domain.Subject{}, ErrRefreshTokenInvalid
	}
	return *person, nil
}

// refreshTokenReused names the app that sent the token again, which may not be the one it was issued to.
func refreshTokenReused(t *domain.RefreshToken, sentBy domain.ClientID) audit.Event {
	return audit.Event{
		Actor: audit.AnonymousActor, Action: actionIssueUserTokens,
		Target: &audit.Target{Type: "users", ID: strconv.FormatInt(t.Grant().Account().Int64(), 10)}, Result: audit.Failure, Reason: reasonRefreshTokenReused,
		Details: map[string]any{"client_id": sentBy.String(), "issued_to": t.Grant().Client().String()},
	}
}

const reasonRefreshTokenReused = "refresh_token_reused"
