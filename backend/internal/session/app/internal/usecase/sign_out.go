package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// SignOutUsecase deletes the refresh session of a refresh token. A token without a session deletes nothing.
type SignOutUsecase struct{ deps SignOutDeps }

type SignOutDeps struct {
	LegacyRefreshTokenCodecPort port.LegacyRefreshTokenCodecPort
	RefreshSessionRepository    domain.RefreshSessionRepository
}

type SignOutInput struct {
	RefreshToken string
}

func NewSignOutUsecase(deps SignOutDeps) *SignOutUsecase {
	return &SignOutUsecase{deps: deps}
}

func (u *SignOutUsecase) Run(ctx context.Context, input SignOutInput) (err error) {
	defer derrors.Wrap(&err, "session.SignOutUsecase.Run")
	if input.RefreshToken == "" {
		return ErrNotSignedIn
	}
	claims, err := u.deps.LegacyRefreshTokenCodecPort.Peek(ctx, input.RefreshToken)
	if err != nil {
		return nil
	}
	sid, ok := domain.ParseRefreshClaims(claims, domain.DefaultAudience())
	if !ok {
		return nil
	}
	err = u.deps.RefreshSessionRepository.Delete(ctx, sid, func(session *domain.RefreshSession) error {
		session.SignOut()
		return nil
	})
	if errors.Is(err, domain.ErrRefreshSessionNotFound) {
		return nil
	}
	return err
}
