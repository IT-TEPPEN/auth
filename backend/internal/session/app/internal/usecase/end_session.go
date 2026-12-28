package usecase

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// EndSessionUsecase signs a person out at an app's request (RP-Initiated Logout). The app proves the
// request with the ID token it got for the person; the browser is signed out only if it is that
// person's, as the screen's sign-out does: the sign-in and the legacy session both stop (ADR-027 §5).
type EndSessionUsecase struct{ deps EndSessionDeps }

type EndSessionDeps struct {
	IDTokenHintReaderPort       port.IDTokenHintReaderPort
	SSOClientPort               port.SSOClientPort
	SignInRepository            domain.SignInRepository
	LegacyRefreshTokenCodecPort port.LegacyRefreshTokenCodecPort
	RefreshSessionRepository    domain.RefreshSessionRepository
	AuditLogPort                port.AuditLogPort
}

// EndSessionInput holds the parameters as the app sent them, and the browser's cookies.
type EndSessionInput struct {
	IDTokenHint           string
	ClientID              string // optional; it must be the ID token's
	PostLogoutRedirectURI string // optional
	State                 string
	RefreshToken          string // the legacy refresh_token cookie
	SignInKey             string // the sign-in cookie
}

type EndSessionOutput struct {
	// RedirectURI is the post_logout_redirect_uri with the state, or "" if the app sent none.
	RedirectURI string
	// SignedOut: the browser was the person's, and its cookies are to go.
	SignedOut bool
}

func NewEndSessionUsecase(deps EndSessionDeps) *EndSessionUsecase {
	return &EndSessionUsecase{deps: deps}
}

// Run is ErrIDTokenHintRequired, ErrIDTokenHintInvalid or ErrPostLogoutRedirectURINotRegistered for
// a request it refuses, before it changes anything. Nothing vouches for the redirect then.
func (u *EndSessionUsecase) Run(ctx context.Context, input EndSessionInput) (_ EndSessionOutput, err error) {
	defer derrors.Wrap(&err, "session.EndSessionUsecase.Run")
	if input.IDTokenHint == "" {
		return EndSessionOutput{}, ErrIDTokenHintRequired
	}
	hint, err := u.deps.IDTokenHintReaderPort.Read(ctx, input.IDTokenHint)
	switch {
	case errors.Is(err, domain.ErrTokenInvalid):
		return EndSessionOutput{}, ErrIDTokenHintInvalid
	case err != nil:
		return EndSessionOutput{}, err
	case input.ClientID != "" && input.ClientID != hint.Client().String():
		return EndSessionOutput{}, ErrIDTokenHintInvalid
	}
	client, err := u.deps.SSOClientPort.Find(ctx, hint.Client())
	switch {
	case err != nil:
		return EndSessionOutput{}, err
	case client == nil:
		return EndSessionOutput{}, ErrIDTokenHintInvalid
	case input.PostLogoutRedirectURI != "" && !slices.Contains(client.PostLogoutRedirectURIs, input.PostLogoutRedirectURI):
		return EndSessionOutput{}, ErrPostLogoutRedirectURINotRegistered
	}
	output := EndSessionOutput{RedirectURI: withState(input.PostLogoutRedirectURI, input.State)}

	hash, err := domain.NewSignInKeyHash(secret.Hash(input.SignInKey))
	if input.SignInKey == "" || err != nil {
		return output, nil
	}
	err = u.deps.SignInRepository.UpdateByKey(ctx, hash, func(_ context.Context, s *domain.SignIn) error {
		if s.Account() == hint.Person() {
			output.SignedOut = true
			s.End()
		}
		return nil
	})
	switch {
	case errors.Is(err, domain.ErrSignInNotFound):
		return output, nil
	case err != nil:
		return EndSessionOutput{}, err
	case !output.SignedOut:
		return output, nil
	}
	// The legacy session of the screen, recorded below with the app rather than as the screen's
	// sign-out.
	if claims, err := u.deps.LegacyRefreshTokenCodecPort.Peek(ctx, input.RefreshToken); input.RefreshToken != "" && err == nil {
		if sid, ok := domain.ParseRefreshClaims(claims, domain.DefaultAudience()); ok && sid.AccountID() == hint.Person() {
			err := u.deps.RefreshSessionRepository.Delete(ctx, sid, func(context.Context, *domain.RefreshSession) error { return nil })
			if err != nil && !errors.Is(err, domain.ErrRefreshSessionNotFound) {
				return EndSessionOutput{}, err
			}
		}
	}
	err = u.deps.AuditLogPort.Record(ctx, audit.Event{
		Actor: audit.UserActor(hint.Person().Int64()), Action: actionSignOut,
		Target: &audit.Target{Type: "users", ID: strconv.FormatInt(hint.Person().Int64(), 10)}, Result: audit.Success,
		Details: map[string]any{"client_id": hint.Client().String()},
	})
	return output, err
}

func withState(uri, state string) string {
	if uri == "" || state == "" {
		return uri
	}
	u, err := url.Parse(uri) // registered, so it parses
	if err != nil {
		return uri
	}
	q := u.Query()
	q.Set("state", state)
	u.RawQuery = q.Encode()
	return u.String()
}
