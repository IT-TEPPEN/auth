package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RefreshSystemUserTokensUsecase issues new tokens for the system user of a refresh token. System
// users have no refresh sessions, so the refresh token stays valid.
type RefreshSystemUserTokensUsecase struct{ deps RefreshSystemUserTokensDeps }

type RefreshSystemUserTokensDeps struct {
	SystemUserDirectoryPort     port.SystemUserDirectoryPort
	LegacyAccessTokenCodecPort  port.LegacyAccessTokenCodecPort
	LegacyRefreshTokenCodecPort port.LegacyRefreshTokenCodecPort
}

type RefreshSystemUserTokensInput struct {
	RefreshToken string
}

type RefreshSystemUserTokensOutput struct {
	Tokens *SystemTokens
}

func NewRefreshSystemUserTokensUsecase(deps RefreshSystemUserTokensDeps) *RefreshSystemUserTokensUsecase {
	return &RefreshSystemUserTokensUsecase{deps: deps}
}

func (u *RefreshSystemUserTokensUsecase) Run(ctx context.Context, input RefreshSystemUserTokensInput) (_ RefreshSystemUserTokensOutput, err error) {
	defer derrors.Wrap(&err, "session.RefreshSystemUserTokensUsecase.Run")
	claims, err := u.deps.LegacyRefreshTokenCodecPort.Decode(ctx, input.RefreshToken, nil)
	switch {
	case errors.Is(err, domain.ErrTokenExpired):
		return RefreshSystemUserTokensOutput{}, ErrSystemRefreshTokenExpired
	case errors.Is(err, domain.ErrTokenMissing), errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrTokenAudience):
		return RefreshSystemUserTokensOutput{}, ErrInvalidSystemRefreshToken
	case err != nil:
		return RefreshSystemUserTokensOutput{}, err
	}
	id, ok := domain.ParseSystemRefreshClaims(claims)
	if !ok {
		return RefreshSystemUserTokensOutput{}, ErrInvalidSystemRefreshToken
	}
	subject, err := u.deps.SystemUserDirectoryPort.ByID(ctx, id)
	if err != nil {
		return RefreshSystemUserTokensOutput{}, err
	}
	if subject == nil || subject.Deleted {
		return RefreshSystemUserTokensOutput{}, ErrSystemUserNotFound
	}
	tokens, err := systemTokens(ctx, u.deps.LegacyAccessTokenCodecPort, u.deps.LegacyRefreshTokenCodecPort, *subject)
	if err != nil {
		return RefreshSystemUserTokensOutput{}, err
	}
	return RefreshSystemUserTokensOutput{Tokens: tokens}, nil
}
