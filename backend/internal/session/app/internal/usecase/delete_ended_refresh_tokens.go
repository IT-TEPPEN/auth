package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// DeleteEndedRefreshTokensUsecase removes the refresh tokens of sign-ins past MaxSignInLifetime,
// which no one can use any more. The server runs it now and then.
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
	_, err = u.deps.RefreshTokenRepository.DeleteOfSignInsBefore(ctx, u.deps.Now().Add(-domain.MaxSignInLifetime))
	return err
}
