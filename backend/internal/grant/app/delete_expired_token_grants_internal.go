package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/grant/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// DeleteExpiredTokenGrantsInternalUsecase removes the grants whose tokens expired. The server runs it
// now and then.
type DeleteExpiredTokenGrantsInternalUsecase struct {
	deps DeleteExpiredTokenGrantsInternalDeps
}

type DeleteExpiredTokenGrantsInternalDeps struct {
	TokenGrantRepository domain.TokenGrantRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewDeleteExpiredTokenGrantsInternalUsecase(deps DeleteExpiredTokenGrantsInternalDeps) *DeleteExpiredTokenGrantsInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &DeleteExpiredTokenGrantsInternalUsecase{deps: deps}
}

func (u *DeleteExpiredTokenGrantsInternalUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "grant.DeleteExpiredTokenGrantsInternalUsecase.Run")
	return u.deps.TokenGrantRepository.DeleteExpiredBefore(ctx, u.deps.Now())
}
