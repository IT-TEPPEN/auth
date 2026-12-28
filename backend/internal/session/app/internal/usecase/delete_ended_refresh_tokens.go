package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// DeleteEndedRefreshTokensUsecase removes the refresh tokens no one can use any more: of sign-ins
// past MaxSignInLifetime, and offline ones unused for OfflineRefreshTokenIdle. The server runs it now
// and then.
type DeleteEndedRefreshTokensUsecase struct {
	deps DeleteEndedRefreshTokensDeps
}

type DeleteEndedRefreshTokensDeps struct {
	RefreshTokenRepository domain.RefreshTokenRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewDeleteEndedRefreshTokensUsecase(deps DeleteEndedRefreshTokensDeps) *DeleteEndedRefreshTokensUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &DeleteEndedRefreshTokensUsecase{deps: deps}
}

func (u *DeleteEndedRefreshTokensUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.DeleteEndedRefreshTokensUsecase.Run")
	now := u.deps.Now()
	if _, err := u.deps.RefreshTokenRepository.DeleteOfSignInsBefore(ctx, now.Add(-domain.MaxSignInLifetime)); err != nil {
		return err
	}
	_, err = u.deps.RefreshTokenRepository.DeleteOfflineUnusedSince(ctx, now.Add(-domain.OfflineRefreshTokenIdle))
	return err
}
