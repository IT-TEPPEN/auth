package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// CheckOrganizationExistsInternalUsecase is used by the account context. A deleted organization does not exist.
type CheckOrganizationExistsInternalUsecase struct {
	deps CheckOrganizationExistsInternalDeps
}

type CheckOrganizationExistsInternalDeps struct {
	OrganizationRepository domain.OrganizationRepository
}

type CheckOrganizationExistsInternalInput struct {
	OrganizationID int64
}

type CheckOrganizationExistsInternalOutput struct {
	Exists bool
}

func NewCheckOrganizationExistsInternalUsecase(deps CheckOrganizationExistsInternalDeps) *CheckOrganizationExistsInternalUsecase {
	return &CheckOrganizationExistsInternalUsecase{deps: deps}
}

func (u *CheckOrganizationExistsInternalUsecase) Run(ctx context.Context, input CheckOrganizationExistsInternalInput) (_ CheckOrganizationExistsInternalOutput, err error) {
	defer derrors.Wrap(&err, "organization.CheckOrganizationExistsInternalUsecase.Run")
	hierarchy, id, err := load(ctx, u.deps.OrganizationRepository, input.OrganizationID)
	if errors.Is(err, domain.ErrNotFound) {
		return CheckOrganizationExistsInternalOutput{}, nil
	}
	if err != nil {
		return CheckOrganizationExistsInternalOutput{}, err
	}
	return CheckOrganizationExistsInternalOutput{Exists: hierarchy.Find(id) != nil}, nil
}
