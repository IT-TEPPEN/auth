package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// GetOrganizationNamesUsecase reads the names for token claims.
type GetOrganizationNamesUsecase struct{ deps GetOrganizationNamesDeps }

type GetOrganizationNamesDeps struct {
	OrganizationRepository domain.OrganizationRepository
	NameHistoryPort        port.NameHistoryPort
}

type GetOrganizationNamesInput struct {
	OrganizationID int64
}

type GetOrganizationNamesOutput struct {
	// Names is nil if the ID was never used. A deleted organization keeps its name but has no full name.
	Names *port.Names
}

func NewGetOrganizationNamesUsecase(deps GetOrganizationNamesDeps) *GetOrganizationNamesUsecase {
	return &GetOrganizationNamesUsecase{deps: deps}
}

func (u *GetOrganizationNamesUsecase) Run(ctx context.Context, input GetOrganizationNamesInput) (_ GetOrganizationNamesOutput, err error) {
	defer derrors.Wrap(&err, "organization.GetOrganizationNamesUsecase.Run")
	hierarchy, id, err := load(ctx, u.deps.OrganizationRepository, input.OrganizationID)
	if errors.Is(err, domain.ErrNotFound) {
		return GetOrganizationNamesOutput{}, nil
	}
	if err != nil {
		return GetOrganizationNamesOutput{}, err
	}
	if organization := hierarchy.Find(id); organization != nil {
		fullName, err := hierarchy.FullName(id)
		if err != nil {
			return GetOrganizationNamesOutput{}, err
		}
		return GetOrganizationNamesOutput{Names: &port.Names{Name: organization.Name().String(), FullName: fullName}}, nil
	}
	names, err := u.deps.NameHistoryPort.NamesOf(ctx, []int64{input.OrganizationID})
	if err != nil {
		return GetOrganizationNamesOutput{}, err
	}
	if name, ok := names[input.OrganizationID]; ok {
		return GetOrganizationNamesOutput{Names: &port.Names{Name: name}}, nil
	}
	return GetOrganizationNamesOutput{}, nil
}
