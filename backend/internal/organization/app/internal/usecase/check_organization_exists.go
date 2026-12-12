package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// CheckOrganizationExistsUsecase is used by the account context. A deleted organization does not exist.
type CheckOrganizationExistsUsecase struct{ deps CheckOrganizationExistsDeps }

type CheckOrganizationExistsDeps struct {
	OrganizationRepository domain.OrganizationRepository
}

type CheckOrganizationExistsInput struct {
	OrganizationID int64
}

type CheckOrganizationExistsOutput struct {
	Exists bool
}

func NewCheckOrganizationExistsUsecase(deps CheckOrganizationExistsDeps) *CheckOrganizationExistsUsecase {
	return &CheckOrganizationExistsUsecase{deps: deps}
}

func (u *CheckOrganizationExistsUsecase) Run(ctx context.Context, input CheckOrganizationExistsInput) (_ CheckOrganizationExistsOutput, err error) {
	defer derrors.Wrap(&err, "organization.CheckOrganizationExistsUsecase.Run")
	hierarchy, id, err := load(ctx, u.deps.OrganizationRepository, input.OrganizationID)
	if errors.Is(err, domain.ErrNotFound) {
		return CheckOrganizationExistsOutput{}, nil
	}
	if err != nil {
		return CheckOrganizationExistsOutput{}, err
	}
	return CheckOrganizationExistsOutput{Exists: hierarchy.Find(id) != nil}, nil
}
