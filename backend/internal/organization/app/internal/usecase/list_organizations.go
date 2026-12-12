package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type ListOrganizationsUsecase struct{ deps ListOrganizationsDeps }

type ListOrganizationsDeps struct {
	OrganizationRepository domain.OrganizationRepository
}

type ListOrganizationsOutput struct {
	// Organizations are ordered by ID.
	Organizations []*domain.Organization
}

func NewListOrganizationsUsecase(deps ListOrganizationsDeps) *ListOrganizationsUsecase {
	return &ListOrganizationsUsecase{deps: deps}
}

func (u *ListOrganizationsUsecase) Run(ctx context.Context) (_ ListOrganizationsOutput, err error) {
	defer derrors.Wrap(&err, "organization.ListOrganizationsUsecase.Run")
	hierarchy, err := u.deps.OrganizationRepository.Load(ctx)
	if err != nil {
		return ListOrganizationsOutput{}, err
	}
	return ListOrganizationsOutput{Organizations: hierarchy.All()}, nil
}
