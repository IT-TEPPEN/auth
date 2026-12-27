package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// AuthorizationDeps are shared by the use cases of /oauth2/authorize (ADR-010 §2).
type AuthorizationDeps struct {
	SSOClientPort                  port.SSOClientPort
	AuthorizationRequestRepository domain.AuthorizationRequestRepository
	SignInRepository               domain.SignInRepository
	// SignInIdle is REFRESH_TOKEN_LIMIT: a sign-in ends when unused for this long (ADR-027 §2).
	SignInIdle time.Duration
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// Authorization is where the browser goes next: to the sign-in screen with SignInFor, or else with
// Code and State to RedirectURI.
type Authorization struct {
	SignInFor   string // the request to resume after signing in
	Code        string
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

func (a authorizer) client(ctx context.Context, rawID string) (domain.ClientID, *port.SSOClient, error) {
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
	err = a.deps.SignInRepository.UpdateByKey(ctx, hash, func(s *domain.SignIn) error {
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
