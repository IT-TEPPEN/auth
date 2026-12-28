package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// WithdrawApprovalUsecase: an administrator takes an app's approval away, with its key
// (DELETE /api/v3/apps/{id}/approval, ADR-026 §8).
type WithdrawApprovalUsecase struct{ deps WithdrawApprovalDeps }

type WithdrawApprovalDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type WithdrawApprovalInput struct {
	Actor principal.Principal
	AppID string // from the path
}

func NewWithdrawApprovalUsecase(deps WithdrawApprovalDeps) *WithdrawApprovalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &WithdrawApprovalUsecase{deps: deps}
}

func (u *WithdrawApprovalUsecase) Run(ctx context.Context, in WithdrawApprovalInput) (err error) {
	defer derrors.Wrap(&err, "client.WithdrawApprovalUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return domain.ErrAppNotFound
	}
	if !in.Actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedApproveApp, actionWithdrawApproval, appTarget(id))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.AppRepository.Update(ctx, id, func(_ context.Context, app *domain.App) error { return app.WithdrawApproval(by, u.deps.Now()) })
}
