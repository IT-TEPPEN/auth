package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// DeleteExpiredTemporaryTokensInternalUsecase: the server runs it now and then.
type DeleteExpiredTemporaryTokensInternalUsecase struct {
	deps DeleteExpiredTemporaryTokensInternalDeps
}

type DeleteExpiredTemporaryTokensInternalDeps struct {
	TemporaryTokenRepository domain.TemporaryTokenRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewDeleteExpiredTemporaryTokensInternalUsecase(deps DeleteExpiredTemporaryTokensInternalDeps) *DeleteExpiredTemporaryTokensInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &DeleteExpiredTemporaryTokensInternalUsecase{deps: deps}
}

func (u *DeleteExpiredTemporaryTokensInternalUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.DeleteExpiredTemporaryTokensInternalUsecase.Run")
	return u.deps.TemporaryTokenRepository.DeleteExpiredBefore(ctx, u.deps.Now())
}
