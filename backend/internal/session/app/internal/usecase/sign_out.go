package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// SignOutUsecase deletes the refresh session of a refresh token, and ends the sign-in of the sign-in
// cookie (ADR-027 §3). A token without a session, or a cookie without a sign-in, changes nothing.
type SignOutUsecase struct{ deps SignOutDeps }

type SignOutDeps struct {
	LegacyRefreshTokenCodecPort port.LegacyRefreshTokenCodecPort
	RefreshSessionRepository    domain.RefreshSessionRepository
	SignInRepository            domain.SignInRepository
}

type SignOutInput struct {
	RefreshToken string
	SignInKey    string // the sign-in cookie's value
}

func NewSignOutUsecase(deps SignOutDeps) *SignOutUsecase {
	return &SignOutUsecase{deps: deps}
}

func (u *SignOutUsecase) Run(ctx context.Context, input SignOutInput) (err error) {
	defer derrors.Wrap(&err, "session.SignOutUsecase.Run")
	if hash, err := domain.NewSignInKeyHash(secret.Hash(input.SignInKey)); input.SignInKey != "" && err == nil {
		err := u.deps.SignInRepository.UpdateByKey(ctx, hash, func(_ context.Context, s *domain.SignIn) error {
			s.End()
			return nil
		})
		if err != nil && !errors.Is(err, domain.ErrSignInNotFound) {
			return err
		}
	}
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
	err = u.deps.RefreshSessionRepository.Delete(ctx, sid, func(_ context.Context, session *domain.RefreshSession) error {
		session.SignOut()
		return nil
	})
	if errors.Is(err, domain.ErrRefreshSessionNotFound) {
		return nil
	}
	return err
}
