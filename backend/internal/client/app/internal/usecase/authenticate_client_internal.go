package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// AuthenticateClientInternalUsecase: the session context checks the app that calls the token endpoint
// (RFC 6749 §2.3, ADR-026 §7).
type AuthenticateClientInternalUsecase struct {
	deps AuthenticateClientInternalDeps
}

type AuthenticateClientInternalDeps struct {
	SSOSettingsRepository domain.SSOSettingsRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type AuthenticateClientInternalInput struct {
	ClientID     string
	ClientSecret string // "" for none
}

type AuthenticateClientInternalOutput struct {
	// Authenticated is false for an unknown client_id too.
	Authenticated bool
}

func NewAuthenticateClientInternalUsecase(deps AuthenticateClientInternalDeps) *AuthenticateClientInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &AuthenticateClientInternalUsecase{deps: deps}
}

func (u *AuthenticateClientInternalUsecase) Run(ctx context.Context, in AuthenticateClientInternalInput) (_ AuthenticateClientInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.AuthenticateClientInternalUsecase.Run")
	id, err := domain.NewAppID(in.ClientID)
	if err != nil {
		return AuthenticateClientInternalOutput{}, nil
	}
	var hash domain.ClientSecretHash
	if in.ClientSecret != "" {
		if hash, err = domain.NewClientSecretHash(secret.Hash(in.ClientSecret)); err != nil {
			return AuthenticateClientInternalOutput{}, err
		}
	}
	settings, err := u.deps.SSOSettingsRepository.Find(ctx, id)
	if err != nil || settings == nil {
		return AuthenticateClientInternalOutput{}, err
	}
	return AuthenticateClientInternalOutput{Authenticated: settings.Authenticates(hash, u.deps.Now())}, nil
}
