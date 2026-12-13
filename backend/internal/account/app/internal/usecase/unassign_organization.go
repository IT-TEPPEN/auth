package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// UnassignOrganizationUsecase: an admin takes a user out of whatever organization it belongs to
// (DELETE /api/organizations/:id/members/:user_id).
type UnassignOrganizationUsecase struct{ deps UnassignOrganizationDeps }

type UnassignOrganizationDeps struct {
	AccountRepository domain.AccountRepository
}

type UnassignOrganizationInput struct {
	Actor  principal.Principal
	UserID int64
}

func NewUnassignOrganizationUsecase(deps UnassignOrganizationDeps) *UnassignOrganizationUsecase {
	return &UnassignOrganizationUsecase{deps: deps}
}

func (u *UnassignOrganizationUsecase) Run(ctx context.Context, input UnassignOrganizationInput) (err error) {
	defer derrors.Wrap(&err, "account.UnassignOrganizationUsecase.Run")
	if !input.Actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedUnassign, actionUnassignOrganization, userTargetID64(input.UserID))
	}
	by, err := domain.NewID(input.Actor.AccountID())
	if err != nil {
		return err
	}
	id, err := userID(input.UserID)
	if err != nil {
		return err
	}
	err = u.deps.AccountRepository.Update(ctx, id, func(ctx context.Context, a *domain.Account) error {
		if err := checkChangeable(a); err != nil {
			return err
		}
		return a.UnassignOrganization(by)
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return ErrUserNotFound
	}
	return err
}
