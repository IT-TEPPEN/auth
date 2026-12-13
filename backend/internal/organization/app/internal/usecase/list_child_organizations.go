package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type ListChildOrganizationsUsecase struct{ deps ListChildOrganizationsDeps }

type ListChildOrganizationsDeps struct {
	OrganizationRepository domain.OrganizationRepository
}

type ListChildOrganizationsInput struct {
	OrganizationID int64
}

type ListChildOrganizationsOutput struct {
	// Organizations are the organization itself and every organization below it, level by level.
	Organizations []*domain.Organization
}

func NewListChildOrganizationsUsecase(deps ListChildOrganizationsDeps) *ListChildOrganizationsUsecase {
	return &ListChildOrganizationsUsecase{deps: deps}
}

func (u *ListChildOrganizationsUsecase) Run(ctx context.Context, input ListChildOrganizationsInput) (_ ListChildOrganizationsOutput, err error) {
	defer derrors.Wrap(&err, "organization.ListChildOrganizationsUsecase.Run")
	hierarchy, id, err := load(ctx, u.deps.OrganizationRepository, input.OrganizationID)
	if err != nil {
		return ListChildOrganizationsOutput{}, err
	}
	subtree, err := hierarchy.Subtree(id)
	if err != nil {
		return ListChildOrganizationsOutput{}, err
	}
	return ListChildOrganizationsOutput{Organizations: subtree}, nil
}
