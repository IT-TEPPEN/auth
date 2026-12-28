package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// AuthenticateClientUsecase: the session context checks the app that calls the token endpoint
// (RFC 6749 §2.3, ADR-026 §7).
type AuthenticateClientUsecase struct{ deps AuthenticateClientDeps }

type AuthenticateClientDeps struct {
	SSOSettingsRepository domain.SSOSettingsRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type AuthenticateClientInput struct {
	ClientID     string
	ClientSecret string // "" for none
}

type AuthenticateClientOutput struct {
	// Authenticated is false for an unknown client_id too.
	Authenticated bool
}

func NewAuthenticateClientUsecase(deps AuthenticateClientDeps) *AuthenticateClientUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &AuthenticateClientUsecase{deps: deps}
}

func (u *AuthenticateClientUsecase) Run(ctx context.Context, in AuthenticateClientInput) (_ AuthenticateClientOutput, err error) {
	defer derrors.Wrap(&err, "client.AuthenticateClientUsecase.Run")
	id, err := domain.NewAppID(in.ClientID)
	if err != nil {
		return AuthenticateClientOutput{}, nil
	}
	var hash domain.ClientSecretHash
	if in.ClientSecret != "" {
		if hash, err = domain.NewClientSecretHash(secret.Hash(in.ClientSecret)); err != nil {
			return AuthenticateClientOutput{}, err
		}
	}
	settings, err := u.deps.SSOSettingsRepository.Find(ctx, id)
	if err != nil || settings == nil {
		return AuthenticateClientOutput{}, err
	}
	return AuthenticateClientOutput{Authenticated: settings.Authenticates(hash, u.deps.Now())}, nil
}
