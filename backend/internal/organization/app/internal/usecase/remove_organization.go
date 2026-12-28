package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RemoveOrganizationUsecase: an admin removes an organization without children
// (DELETE /api/organizations/{id}).
type RemoveOrganizationUsecase struct{ deps RemoveOrganizationDeps }

type RemoveOrganizationDeps struct {
	OrganizationRepository domain.OrganizationRepository
}

type RemoveOrganizationInput struct {
	Actor          principal.Principal
	OrganizationID int64
}

func NewRemoveOrganizationUsecase(deps RemoveOrganizationDeps) *RemoveOrganizationUsecase {
	return &RemoveOrganizationUsecase{deps: deps}
}

func (u *RemoveOrganizationUsecase) Run(ctx context.Context, input RemoveOrganizationInput) (err error) {
	defer derrors.Wrap(&err, "organization.RemoveOrganizationUsecase.Run")
	if !input.Actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedRemove, actionDelete, organizationTarget(input.OrganizationID))
	}
	id, err := domain.NewID(input.OrganizationID)
	if err != nil {
		return domain.ErrNotFound
	}
	by, err := domain.NewAccountID(input.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.OrganizationRepository.Update(ctx, func(_ context.Context, hierarchy *domain.Hierarchy) error {
		return hierarchy.Remove(id, by)
	})
}
