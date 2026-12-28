package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// GetOrganizationNamesInternalUsecase reads the names for token claims.
type GetOrganizationNamesInternalUsecase struct {
	deps GetOrganizationNamesInternalDeps
}

type GetOrganizationNamesInternalDeps struct {
	OrganizationRepository domain.OrganizationRepository
	NameHistoryPort        port.NameHistoryPort
}

type GetOrganizationNamesInternalInput struct {
	OrganizationID int64
}

type GetOrganizationNamesInternalOutput struct {
	// Names is nil if the ID was never used. A deleted organization keeps its name but has no full name.
	Names *port.Names
}

func NewGetOrganizationNamesInternalUsecase(deps GetOrganizationNamesInternalDeps) *GetOrganizationNamesInternalUsecase {
	return &GetOrganizationNamesInternalUsecase{deps: deps}
}

func (u *GetOrganizationNamesInternalUsecase) Run(ctx context.Context, input GetOrganizationNamesInternalInput) (_ GetOrganizationNamesInternalOutput, err error) {
	defer derrors.Wrap(&err, "organization.GetOrganizationNamesInternalUsecase.Run")
	hierarchy, id, err := load(ctx, u.deps.OrganizationRepository, input.OrganizationID)
	if errors.Is(err, domain.ErrNotFound) {
		return GetOrganizationNamesInternalOutput{}, nil
	}
	if err != nil {
		return GetOrganizationNamesInternalOutput{}, err
	}
	if organization := hierarchy.Find(id); organization != nil {
		fullName, err := hierarchy.FullName(id)
		if err != nil {
			return GetOrganizationNamesInternalOutput{}, err
		}
		return GetOrganizationNamesInternalOutput{Names: &port.Names{Name: organization.Name().String(), FullName: fullName}}, nil
	}
	names, err := u.deps.NameHistoryPort.NamesOf(ctx, []int64{input.OrganizationID})
	if err != nil {
		return GetOrganizationNamesInternalOutput{}, err
	}
	if name, ok := names[input.OrganizationID]; ok {
		return GetOrganizationNamesInternalOutput{Names: &port.Names{Name: name}}, nil
	}
	return GetOrganizationNamesInternalOutput{}, nil
}
