package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ApproveGrantUsecase: an owner of the API's app, or an administrator, grants a request, or one they
// rejected before (POST /api/v3/grants/{id}/approve, ADR-026 §4).
type ApproveGrantUsecase struct{ deps ApproveGrantDeps }

type ApproveGrantDeps struct {
	GrantRepository domain.GrantRepository
	APIRepository   domain.APIRepository
	AppRepository   domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ApproveGrantInput struct {
	Actor   principal.Principal
	GrantID string // from the path
}

type ApproveGrantOutput struct {
	Grant *domain.Grant // after the change
	App   *domain.App   // the app that uses the scope
}

func NewApproveGrantUsecase(deps ApproveGrantDeps) *ApproveGrantUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ApproveGrantUsecase{deps: deps}
}

func (u *ApproveGrantUsecase) Run(ctx context.Context, in ApproveGrantInput) (_ ApproveGrantOutput, err error) {
	defer derrors.Wrap(&err, "client.ApproveGrantUsecase.Run")
	id, err := domain.NewGrantID(in.GrantID)
	if err != nil {
		return ApproveGrantOutput{}, domain.ErrGrantNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ApproveGrantOutput{}, err
	}
	var approved *domain.Grant
	err = u.deps.GrantRepository.Update(ctx, id, func(ctx context.Context, grant *domain.Grant) error {
		api, err := u.deps.APIRepository.Find(ctx, grant.API())
		if err != nil {
			return err
		}
		decides, err := decidesOn(ctx, in.Actor, api, u.deps.AppRepository)
		if err != nil {
			return err
		}
		if !decides {
			return audit.Deny(ErrNotAllowedDecideGrant, actionApproveGrant, grantTarget(id))
		}
		approved = grant
		return grant.Approve(by, u.deps.Now())
	})
	if err != nil {
		return ApproveGrantOutput{}, err
	}
	app, err := u.deps.AppRepository.Find(ctx, approved.App())
	if err != nil {
		return ApproveGrantOutput{}, err
	}
	return ApproveGrantOutput{Grant: approved, App: app}, nil
}
