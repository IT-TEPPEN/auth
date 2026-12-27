package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RequestApprovalUsecase: an owner requests the approval with the registration their app started
// (POST /api/v3/app-registrations/{user_code}/request, ADR-026 §8).
type RequestApprovalUsecase struct{ deps RequestApprovalDeps }

type RequestApprovalDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RequestApprovalInput struct {
	Actor         principal.Principal
	UserCode      string // from the path
	RepositoryURL string
}

type RequestApprovalOutput struct {
	App          *domain.App // after the change
	Registration domain.Registration
}

func NewRequestApprovalUsecase(deps RequestApprovalDeps) *RequestApprovalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RequestApprovalUsecase{deps: deps}
}

func (u *RequestApprovalUsecase) Run(ctx context.Context, in RequestApprovalInput) (_ RequestApprovalOutput, err error) {
	defer derrors.Wrap(&err, "client.RequestApprovalUsecase.Run")
	repository, err := domain.ValidateApprovalRequest(in.RepositoryURL)
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	found, code, err := findRegistration(ctx, u.deps.AppRepository, in.UserCode)
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	if !isOwner(in.Actor, found) {
		return RequestApprovalOutput{}, audit.Deny(ErrNotAllowedRequestApproval, actionRequestApproval, appTarget(found.ID()))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	var requested *domain.App
	err = u.deps.AppRepository.Update(ctx, found.ID(), func(app *domain.App) error {
		requested = app
		return app.RequestApproval(code, repository, by, u.deps.Now())
	})
	if err != nil {
		return RequestApprovalOutput{}, err
	}
	registration, _ := requested.RegistrationOf(code)
	return RequestApprovalOutput{App: requested, Registration: registration}, nil
}
