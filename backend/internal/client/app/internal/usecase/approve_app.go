package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ApproveAppUsecase: an administrator approves the app with the key an owner requested the approval
// with (POST /api/v3/apps/{id}/approval-requests/{request_id}/approve, ADR-026 §8).
type ApproveAppUsecase struct{ deps ApproveAppDeps }

type ApproveAppDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ApproveAppInput struct {
	Actor     principal.Principal
	AppID     string // from the path
	RequestID string // from the path; the one the administrator read
}

type ApproveAppOutput struct {
	App *domain.App // after the change
}

func NewApproveAppUsecase(deps ApproveAppDeps) *ApproveAppUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ApproveAppUsecase{deps: deps}
}

func (u *ApproveAppUsecase) Run(ctx context.Context, in ApproveAppInput) (_ ApproveAppOutput, err error) {
	defer derrors.Wrap(&err, "client.ApproveAppUsecase.Run")
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return ApproveAppOutput{}, domain.ErrAppNotFound
	}
	if !in.Actor.IsAdmin() {
		return ApproveAppOutput{}, audit.Deny(ErrNotAllowedApproveApp, actionApproveApp, appTarget(appID))
	}
	requestID, err := domain.NewApprovalRequestID(in.RequestID)
	if err != nil {
		return ApproveAppOutput{}, domain.ErrApprovalRequestNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ApproveAppOutput{}, err
	}
	var approved *domain.App
	err = u.deps.AppRepository.Update(ctx, appID, func(_ context.Context, app *domain.App) error {
		approved = app
		return app.Approve(requestID, by, u.deps.Now())
	})
	if err != nil {
		return ApproveAppOutput{}, err
	}
	return ApproveAppOutput{App: approved}, nil
}
