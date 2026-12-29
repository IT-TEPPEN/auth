package app

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// AuthorizationDeps are shared by the use cases of /oauth2/authorize (ADR-010 §2).
type AuthorizationDeps struct {
	SSOClientPort                  SSOClientPort
	ConsentPort                    ConsentPort
	APIPort                        APIPort
	AuthorizationRequestRepository domain.AuthorizationRequestRepository
	SignInRepository               domain.SignInRepository
	// SignInIdle is REFRESH_TOKEN_LIMIT: a sign-in ends when unused for this long (ADR-027 §2).
	SignInIdle time.Duration
	// ResourceAudience is the auth app's own API (ADR-026 §6).
	ResourceAudience domain.ResourceAudience
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// Authorization is where the browser goes next: to the sign-in screen with SignInFor, to the consent
// screen with ConsentFor, or else back to RedirectURI with State, and with Code unless the person
// Refused the app.
type Authorization struct {
	SignInFor   string // the request to resume after signing in
	ConsentFor  string // the request to resume after the consent screen
	Code        string
	Refused     bool
	RedirectURI string
	State       string
}

const (
	authorizationRequestIDLength = 32
	authorizationCodeLength      = 32
)

type authorizer struct{ deps AuthorizationDeps }

func (a authorizer) now() time.Time {
	if a.deps.Now != nil {
		return a.deps.Now()
	}
	return time.Now()
}

func (a authorizer) client(ctx context.Context, rawID string) (domain.ClientID, *SSOClient, error) {
	id, err := domain.NewClientID(rawID)
	if err != nil {
		return domain.ClientID{}, nil, ErrUnknownClient
	}
	client, err := a.deps.SSOClientPort.Find(ctx, id)
	if err != nil {
		return domain.ClientID{}, nil, err
	}
	if client == nil {
		return domain.ClientID{}, nil, ErrUnknownClient
	}
	return id, client, nil
}

// currentSignIn is the browser's valid sign-in, kept going for another idle period; nil if it has none.
func (a authorizer) currentSignIn(ctx context.Context, key string) (*domain.SignIn, error) {
	if key == "" {
		return nil, nil
	}
	hash, err := domain.NewSignInKeyHash(secret.Hash(key))
	if err != nil {
		return nil, nil
	}
	var current *domain.SignIn
	err = a.deps.SignInRepository.UpdateByKey(ctx, hash, func(_ context.Context, s *domain.SignIn) error {
		if err := s.Use(a.now(), a.deps.SignInIdle); err != nil {
			return err
		}
		current = s
		return nil
	})
	if errors.Is(err, domain.ErrSignInNotFound) {
		return nil, nil
	}
	return current, err
}

// proceed takes an open request as far as the browser's sign-in allows; the caller stores r.
func (a authorizer) proceed(ctx context.Context, r *domain.AuthorizationRequest, client *SSOClient, signIn *domain.SignIn) (Authorization, error) {
	if client.Stopped {
		return Authorization{}, ErrClientStopped
	}
	if !r.Accepts(signIn) {
		if !r.Interactive() {
			return Authorization{}, ErrLoginRequired
		}
		return Authorization{SignInFor: r.ID().String()}, nil
	}
	allowed, err := a.deps.SSOClientPort.MaySignIn(ctx, r.Client(), signIn.Account(), r.Scopes(), r.APIScopes())
	switch {
	case err != nil:
		return Authorization{}, err
	case !allowed && !r.Interactive():
		return Authorization{}, ErrConsentRequired
	case !allowed:
		return Authorization{ConsentFor: r.ID().String()}, nil
	}
	return a.issueCode(r, signIn)
}

// issueCode issues r's code for the sign-in; the caller stores r.
func (a authorizer) issueCode(r *domain.AuthorizationRequest, s *domain.SignIn) (Authorization, error) {
	code, err := secret.RandomString(authorizationCodeLength)
	if err != nil {
		return Authorization{}, err
	}
	hash, err := domain.NewAuthorizationCodeHash(secret.Hash(code))
	if err != nil {
		return Authorization{}, err
	}
	if err := r.IssueCode(s, hash, a.now()); err != nil {
		return Authorization{}, err
	}
	return Authorization{Code: code, RedirectURI: r.RedirectURI().String(), State: r.State().String()}, nil
}
