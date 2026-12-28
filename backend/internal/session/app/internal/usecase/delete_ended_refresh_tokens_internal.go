package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// DeleteEndedRefreshTokensInternalUsecase removes the refresh tokens no one can use any more: of sign-ins
// past MaxSignInLifetime, and offline ones unused for OfflineRefreshTokenIdle. The server runs it now
// and then.
type DeleteEndedRefreshTokensInternalUsecase struct {
	deps DeleteEndedRefreshTokensInternalDeps
}

type DeleteEndedRefreshTokensInternalDeps struct {
	RefreshTokenRepository domain.RefreshTokenRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewDeleteEndedRefreshTokensInternalUsecase(deps DeleteEndedRefreshTokensInternalDeps) *DeleteEndedRefreshTokensInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &DeleteEndedRefreshTokensInternalUsecase{deps: deps}
}

func (u *DeleteEndedRefreshTokensInternalUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.DeleteEndedRefreshTokensInternalUsecase.Run")
	now := u.deps.Now()
	if _, err := u.deps.RefreshTokenRepository.DeleteOfSignInsBefore(ctx, now.Add(-domain.MaxSignInLifetime)); err != nil {
		return err
	}
	_, err = u.deps.RefreshTokenRepository.DeleteOfflineUnusedSince(ctx, now.Add(-domain.OfflineRefreshTokenIdle))
	return err
}
