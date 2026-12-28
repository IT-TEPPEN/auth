package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// AuthenticateSystemUserUsecase verifies a system user's standard-format access token for this app's
// own API, as any receiver does (ADR-020 §3).
type AuthenticateSystemUserUsecase struct{ deps AuthenticateSystemUserDeps }

type AuthenticateSystemUserDeps struct {
	StandardAccessTokenCodecPort StandardAccessTokenCodecPort
	ClientStatusPort             ClientStatusPort
	// ResourceAudience is the identifier of one of this app's own APIs.
	ResourceAudience domain.ResourceAudience
}

type AuthenticateSystemUserInput struct {
	AccessToken string
}

type AuthenticateSystemUserOutput struct {
	SystemUserID string
	Scopes       domain.ScopeSet
}

func NewAuthenticateSystemUserUsecase(deps AuthenticateSystemUserDeps) *AuthenticateSystemUserUsecase {
	return &AuthenticateSystemUserUsecase{deps: deps}
}

// Run returns ErrNotStandardFormat, ErrInvalidAccessToken or ErrAccessTokenExpired for a token it refuses.
// Every token of an app an administrator stopped is ErrInvalidAccessToken (ADR-026 §4).
func (u *AuthenticateSystemUserUsecase) Run(ctx context.Context, input AuthenticateSystemUserInput) (_ AuthenticateSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "session.AuthenticateSystemUserUsecase.Run")
	token, err := u.deps.StandardAccessTokenCodecPort.Verify(ctx, input.AccessToken, u.deps.ResourceAudience)
	switch {
	case errors.Is(err, domain.ErrTokenMissing), errors.Is(err, domain.ErrNotStandardToken):
		return AuthenticateSystemUserOutput{}, ErrNotStandardFormat
	case errors.Is(err, domain.ErrTokenExpired):
		return AuthenticateSystemUserOutput{}, ErrAccessTokenExpired
	case errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrTokenAudience):
		return AuthenticateSystemUserOutput{}, fmt.Errorf("%w: %w", ErrInvalidAccessToken, err)
	case err != nil:
		return AuthenticateSystemUserOutput{}, err
	case !token.Subject().IsSystemUser():
		return AuthenticateSystemUserOutput{}, ErrInvalidAccessToken
	}
	active, err := u.deps.ClientStatusPort.IsActive(ctx, token.Client())
	switch {
	case err != nil:
		return AuthenticateSystemUserOutput{}, err
	case !active:
		return AuthenticateSystemUserOutput{}, ErrInvalidAccessToken
	}
	return AuthenticateSystemUserOutput{SystemUserID: token.Subject().String(), Scopes: token.Scopes()}, nil
}
