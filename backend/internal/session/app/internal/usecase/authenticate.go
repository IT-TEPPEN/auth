package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// AuthenticateUsecase verifies a user's access token. It accepts only users' access tokens (ADR-020).
type AuthenticateUsecase struct{ deps AuthenticateDeps }

type AuthenticateDeps struct {
	LegacyAccessTokenCodecPort port.LegacyAccessTokenCodecPort
}

type AuthenticateInput struct {
	AccessToken string
	// Audience empty means this application.
	Audience string
}

type AuthenticateOutput struct {
	Principal *Principal
}

func NewAuthenticateUsecase(deps AuthenticateDeps) *AuthenticateUsecase {
	return &AuthenticateUsecase{deps: deps}
}

func (u *AuthenticateUsecase) Run(ctx context.Context, input AuthenticateInput) (_ AuthenticateOutput, err error) {
	defer derrors.Wrap(&err, "session.AuthenticateUsecase.Run")
	aud := domain.DefaultAudience()
	if input.Audience != "" {
		if aud, err = domain.NewAudience(input.Audience); err != nil {
			return AuthenticateOutput{}, err
		}
	}
	claims, err := u.deps.LegacyAccessTokenCodecPort.Decode(ctx, input.AccessToken, &aud)
	switch {
	case err == nil && !domain.IsUserAccessClaims(claims):
		return AuthenticateOutput{}, ErrInvalidAccessToken
	case err == nil:
		return AuthenticateOutput{Principal: principalFrom(claims)}, nil
	case errors.Is(err, domain.ErrTokenMissing):
		return AuthenticateOutput{}, ErrNotSignedIn
	case errors.Is(err, domain.ErrTokenExpired):
		return AuthenticateOutput{}, ErrAccessTokenExpired
	case errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrTokenAudience):
		return AuthenticateOutput{}, ErrInvalidAccessToken
	default:
		return AuthenticateOutput{}, err
	}
}
