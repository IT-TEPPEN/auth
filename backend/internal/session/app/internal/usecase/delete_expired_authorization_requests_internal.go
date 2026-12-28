package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// expiredRequestRetention keeps a request this long after it expires: a code traded twice is still
// recognised as one, and the tokens of the first trade can be stopped (RFC 6749 §4.1.2, B4).
const expiredRequestRetention = 24 * time.Hour

// DeleteExpiredAuthorizationRequestsInternalUsecase removes the authorization requests no one can use any
// more. The server runs it now and then.
type DeleteExpiredAuthorizationRequestsInternalUsecase struct {
	deps DeleteExpiredAuthorizationRequestsInternalDeps
}

type DeleteExpiredAuthorizationRequestsInternalDeps struct {
	AuthorizationRequestRepository domain.AuthorizationRequestRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewDeleteExpiredAuthorizationRequestsInternalUsecase(deps DeleteExpiredAuthorizationRequestsInternalDeps) *DeleteExpiredAuthorizationRequestsInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &DeleteExpiredAuthorizationRequestsInternalUsecase{deps: deps}
}

func (u *DeleteExpiredAuthorizationRequestsInternalUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.DeleteExpiredAuthorizationRequestsInternalUsecase.Run")
	_, err = u.deps.AuthorizationRequestRepository.DeleteExpiredBefore(ctx, u.deps.Now().Add(-expiredRequestRetention))
	return err
}
