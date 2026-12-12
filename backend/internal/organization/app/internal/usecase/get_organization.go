package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type GetOrganizationUsecase struct{ deps GetOrganizationDeps }

type GetOrganizationDeps struct {
	OrganizationRepository domain.OrganizationRepository
	MemberReaderPort       port.MemberReaderPort
}

type GetOrganizationInput struct {
	OrganizationID int64
}

type GetOrganizationOutput struct {
	Organization *domain.Organization
	Members      []port.Member
}

func NewGetOrganizationUsecase(deps GetOrganizationDeps) *GetOrganizationUsecase {
	return &GetOrganizationUsecase{deps: deps}
}

func (u *GetOrganizationUsecase) Run(ctx context.Context, input GetOrganizationInput) (_ GetOrganizationOutput, err error) {
	defer derrors.Wrap(&err, "organization.GetOrganizationUsecase.Run")
	hierarchy, id, err := load(ctx, u.deps.OrganizationRepository, input.OrganizationID)
	if err != nil {
		return GetOrganizationOutput{}, err
	}
	organization := hierarchy.Find(id)
	if organization == nil {
		return GetOrganizationOutput{}, domain.ErrNotFound
	}
	members, err := u.deps.MemberReaderPort.Members(ctx, input.OrganizationID)
	if err != nil {
		return GetOrganizationOutput{}, err
	}
	return GetOrganizationOutput{Organization: organization, Members: members}, nil
}
