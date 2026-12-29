package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// DeleteExpiredAccessTokensInternalUsecase removes what is kept of the access tokens that expired. The
// server runs it now and then.
type DeleteExpiredAccessTokensInternalUsecase struct {
	deps DeleteExpiredAccessTokensInternalDeps
}

type DeleteExpiredAccessTokensInternalDeps struct {
	IssuedAccessTokenRepository domain.IssuedAccessTokenRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewDeleteExpiredAccessTokensInternalUsecase(deps DeleteExpiredAccessTokensInternalDeps) *DeleteExpiredAccessTokensInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &DeleteExpiredAccessTokensInternalUsecase{deps: deps}
}

func (u *DeleteExpiredAccessTokensInternalUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.DeleteExpiredAccessTokensInternalUsecase.Run")
	_, err = u.deps.IssuedAccessTokenRepository.DeleteExpiredBefore(ctx, u.deps.Now())
	return err
}
