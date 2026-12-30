package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// WithdrawTokenGrantReceiverUsecase: an administrator takes back the approval of an API as a receiver of
// token grants (DELETE /api/v3/apis/{id}/token-grant-receiver, ADR-010 §1.3).
type WithdrawTokenGrantReceiverUsecase struct {
	deps WithdrawTokenGrantReceiverDeps
}

type WithdrawTokenGrantReceiverDeps struct {
	APIRepository domain.APIRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type WithdrawTokenGrantReceiverInput struct {
	Actor principal.Principal
	APIID string // from the path
}

func NewWithdrawTokenGrantReceiverUsecase(deps WithdrawTokenGrantReceiverDeps) *WithdrawTokenGrantReceiverUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &WithdrawTokenGrantReceiverUsecase{deps: deps}
}

// Run does nothing to an API not approved.
func (u *WithdrawTokenGrantReceiverUsecase) Run(ctx context.Context, in WithdrawTokenGrantReceiverInput) (err error) {
	defer derrors.Wrap(&err, "client.WithdrawTokenGrantReceiverUsecase.Run")
	id, err := domain.NewAPIID(in.APIID)
	if err != nil {
		return domain.ErrAPINotFound
	}
	if !in.Actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedApproveTokenGrantReceiver, actionWithdrawTokenGrantReceiver, apiTarget(id))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.APIRepository.Update(ctx, id, func(_ context.Context, api *domain.API) error {
		return api.WithdrawTokenGrantReceiver(by, u.deps.Now())
	})
}
