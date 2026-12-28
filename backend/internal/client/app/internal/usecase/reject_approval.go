package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RejectApprovalUsecase: an administrator refuses a request for the approval
// (POST /api/v3/apps/{id}/approval-requests/{request_id}/reject, ADR-026 §8).
type RejectApprovalUsecase struct{ deps RejectApprovalDeps }

type RejectApprovalDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RejectApprovalInput struct {
	Actor     principal.Principal
	AppID     string // from the path
	RequestID string // from the path; the one the administrator read
}

type RejectApprovalOutput struct {
	App *domain.App // after the change
}

func NewRejectApprovalUsecase(deps RejectApprovalDeps) *RejectApprovalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RejectApprovalUsecase{deps: deps}
}

func (u *RejectApprovalUsecase) Run(ctx context.Context, in RejectApprovalInput) (_ RejectApprovalOutput, err error) {
	defer derrors.Wrap(&err, "client.RejectApprovalUsecase.Run")
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return RejectApprovalOutput{}, domain.ErrAppNotFound
	}
	if !in.Actor.IsAdmin() {
		return RejectApprovalOutput{}, audit.Deny(ErrNotAllowedApproveApp, actionRejectApproval, appTarget(appID))
	}
	requestID, err := domain.NewApprovalRequestID(in.RequestID)
	if err != nil {
		return RejectApprovalOutput{}, domain.ErrApprovalRequestNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RejectApprovalOutput{}, err
	}
	var rejected *domain.App
	err = u.deps.AppRepository.Update(ctx, appID, func(_ context.Context, app *domain.App) error {
		rejected = app
		return app.RejectApproval(requestID, by, u.deps.Now())
	})
	if err != nil {
		return RejectApprovalOutput{}, err
	}
	return RejectApprovalOutput{App: rejected}, nil
}
