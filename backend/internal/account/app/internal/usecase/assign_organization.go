package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// AssignOrganizationUsecase: an admin puts a user in an organization
// (POST /api/organizations/:id/members).
type AssignOrganizationUsecase struct{ deps AssignOrganizationDeps }

type AssignOrganizationDeps struct {
	AccountRepository         domain.AccountRepository
	OrganizationDirectoryPort port.OrganizationDirectoryPort
}

type AssignOrganizationInput struct {
	Actor          principal.Principal
	UserID         int64
	OrganizationID int64
}

type AssignOrganizationOutput struct {
	User User
}

func NewAssignOrganizationUsecase(deps AssignOrganizationDeps) *AssignOrganizationUsecase {
	return &AssignOrganizationUsecase{deps: deps}
}

func (u *AssignOrganizationUsecase) Run(ctx context.Context, input AssignOrganizationInput) (_ AssignOrganizationOutput, err error) {
	defer derrors.Wrap(&err, "account.AssignOrganizationUsecase.Run")
	if !input.Actor.IsAdmin() {
		return AssignOrganizationOutput{}, audit.DenyWith(ErrNotAllowedAssign, actionAssignOrganization, userTargetID64(input.UserID),
			map[string]any{"organization_id": input.OrganizationID})
	}
	by, err := domain.NewID(input.Actor.AccountID())
	if err != nil {
		return AssignOrganizationOutput{}, err
	}
	id, err := userID(input.UserID)
	if err != nil {
		return AssignOrganizationOutput{}, err
	}
	var account *domain.Account
	err = u.deps.AccountRepository.Update(ctx, id, func(ctx context.Context, a *domain.Account) error {
		account = a
		if err := checkChangeable(a); err != nil {
			return err
		}
		org, err := domain.NewOrganizationID(input.OrganizationID)
		if err != nil {
			return ErrOrganizationNotFound
		}
		exists, err := u.deps.OrganizationDirectoryPort.Exists(ctx, input.OrganizationID)
		if err != nil {
			return err
		}
		if !exists {
			return ErrOrganizationNotFound
		}
		return a.AssignOrganization(by, org)
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return AssignOrganizationOutput{}, ErrUserNotFound
	}
	if err != nil {
		return AssignOrganizationOutput{}, err
	}
	user, err := userOf(ctx, u.deps.OrganizationDirectoryPort, account)
	if err != nil {
		return AssignOrganizationOutput{}, err
	}
	return AssignOrganizationOutput{User: user}, nil
}
