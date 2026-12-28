package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RevokeGrantUsecase ends a grant, whatever its status (DELETE /api/v3/grants/{id}, ADR-026 §4):
// those who decide on it take it back, and the owners of the app that uses it give it up or
// withdraw the request.
type RevokeGrantUsecase struct{ deps RevokeGrantDeps }

type RevokeGrantDeps struct {
	GrantRepository domain.GrantRepository
	APIRepository   domain.APIRepository
	AppRepository   domain.AppRepository
}

type RevokeGrantInput struct {
	Actor   principal.Principal
	GrantID string // from the path
}

func NewRevokeGrantUsecase(deps RevokeGrantDeps) *RevokeGrantUsecase {
	return &RevokeGrantUsecase{deps: deps}
}

func (u *RevokeGrantUsecase) Run(ctx context.Context, in RevokeGrantInput) (err error) {
	defer derrors.Wrap(&err, "client.RevokeGrantUsecase.Run")
	id, err := domain.NewGrantID(in.GrantID)
	if err != nil {
		return domain.ErrGrantNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.GrantRepository.Update(ctx, id, func(ctx context.Context, grant *domain.Grant) error {
		app, err := u.deps.AppRepository.Find(ctx, grant.App())
		if err != nil {
			return err
		}
		if app == nil || !isOwnerOrAdmin(in.Actor, app) {
			api, err := u.deps.APIRepository.Find(ctx, grant.API())
			if err != nil {
				return err
			}
			decides, err := decidesOn(ctx, in.Actor, api, u.deps.AppRepository)
			if err != nil {
				return err
			}
			if !decides {
				return audit.Deny(ErrNotAllowedRevokeGrant, actionRevokeGrant, grantTarget(id))
			}
		}
		return grant.Revoke(by)
	})
}
