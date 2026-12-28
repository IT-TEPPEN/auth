package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// AddOrganizationUsecase: an admin adds an organization (POST /api/organizations).
type AddOrganizationUsecase struct{ deps AddOrganizationDeps }

type AddOrganizationDeps struct {
	OrganizationRepository domain.OrganizationRepository
}

type AddOrganizationInput struct {
	Actor principal.Principal
	Name  string
	// ParentID is nil for a top-level organization.
	ParentID *int64
}

type AddOrganizationOutput struct {
	Organization *domain.Organization
}

func NewAddOrganizationUsecase(deps AddOrganizationDeps) *AddOrganizationUsecase {
	return &AddOrganizationUsecase{deps: deps}
}

func (u *AddOrganizationUsecase) Run(ctx context.Context, input AddOrganizationInput) (_ AddOrganizationOutput, err error) {
	defer derrors.Wrap(&err, "organization.AddOrganizationUsecase.Run")
	if !input.Actor.IsAdmin() {
		return AddOrganizationOutput{}, audit.Deny(ErrNotAllowedAdd, actionCreate, nil)
	}
	name, err := domain.NewName(input.Name)
	if err != nil {
		return AddOrganizationOutput{}, err
	}
	var parentID *domain.ID
	if input.ParentID != nil {
		p, err := domain.NewID(*input.ParentID)
		if err != nil {
			return AddOrganizationOutput{}, domain.ErrParentNotFound
		}
		parentID = &p
	}
	by, err := domain.NewAccountID(input.Actor.AccountID())
	if err != nil {
		return AddOrganizationOutput{}, err
	}
	id, err := u.deps.OrganizationRepository.NextID(ctx)
	if err != nil {
		return AddOrganizationOutput{}, err
	}
	var added *domain.Organization
	err = u.deps.OrganizationRepository.Update(ctx, func(_ context.Context, hierarchy *domain.Hierarchy) error {
		organization, err := hierarchy.Add(id, name, parentID, by)
		added = organization
		return err
	})
	if err != nil {
		return AddOrganizationOutput{}, err
	}
	return AddOrganizationOutput{Organization: added}, nil
}
