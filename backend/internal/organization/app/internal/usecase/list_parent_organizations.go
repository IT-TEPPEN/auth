package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type ListParentOrganizationsUsecase struct{ deps ListParentOrganizationsDeps }

type ListParentOrganizationsDeps struct {
	OrganizationRepository domain.OrganizationRepository
}

type ListParentOrganizationsInput struct {
	OrganizationID int64
}

type ListParentOrganizationsOutput struct {
	// Organizations run from the top level down to the organization itself.
	Organizations []*domain.Organization
}

func NewListParentOrganizationsUsecase(deps ListParentOrganizationsDeps) *ListParentOrganizationsUsecase {
	return &ListParentOrganizationsUsecase{deps: deps}
}

func (u *ListParentOrganizationsUsecase) Run(ctx context.Context, input ListParentOrganizationsInput) (_ ListParentOrganizationsOutput, err error) {
	defer derrors.Wrap(&err, "organization.ListParentOrganizationsUsecase.Run")
	hierarchy, id, err := load(ctx, u.deps.OrganizationRepository, input.OrganizationID)
	if err != nil {
		return ListParentOrganizationsOutput{}, err
	}
	path, err := hierarchy.Path(id)
	if err != nil {
		return ListParentOrganizationsOutput{}, err
	}
	return ListParentOrganizationsOutput{Organizations: path}, nil
}
