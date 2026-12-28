package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RejectGrantUsecase: an owner of the API's app, or an administrator, refuses a request (POST
// /api/v3/grants/{id}/reject, ADR-026 §4). An approved grant is revoked instead.
type RejectGrantUsecase struct{ deps RejectGrantDeps }

type RejectGrantDeps struct {
	GrantRepository domain.GrantRepository
	APIRepository   domain.APIRepository
	AppRepository   domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RejectGrantInput struct {
	Actor   principal.Principal
	GrantID string // from the path
}

type RejectGrantOutput struct {
	Grant *domain.Grant // after the change
	App   *domain.App   // the app that uses the scope
}

func NewRejectGrantUsecase(deps RejectGrantDeps) *RejectGrantUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RejectGrantUsecase{deps: deps}
}

func (u *RejectGrantUsecase) Run(ctx context.Context, in RejectGrantInput) (_ RejectGrantOutput, err error) {
	defer derrors.Wrap(&err, "client.RejectGrantUsecase.Run")
	id, err := domain.NewGrantID(in.GrantID)
	if err != nil {
		return RejectGrantOutput{}, domain.ErrGrantNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RejectGrantOutput{}, err
	}
	var rejected *domain.Grant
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
			return audit.Deny(ErrNotAllowedDecideGrant, actionRejectGrant, grantTarget(id))
		}
		rejected = grant
		return grant.Reject(by, u.deps.Now())
	})
	if err != nil {
		return RejectGrantOutput{}, err
	}
	app, err := u.deps.AppRepository.Find(ctx, rejected.App())
	if err != nil {
		return RejectGrantOutput{}, err
	}
	return RejectGrantOutput{Grant: rejected, App: app}, nil
}
