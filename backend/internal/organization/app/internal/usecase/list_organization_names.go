package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListOrganizationNamesUsecase is used by the account context. Deleted organizations are included.
type ListOrganizationNamesUsecase struct{ deps ListOrganizationNamesDeps }

type ListOrganizationNamesDeps struct {
	NameHistoryPort port.NameHistoryPort
}

type ListOrganizationNamesInput struct {
	OrganizationIDs []int64
}

type ListOrganizationNamesOutput struct {
	// NamesByID leaves out unknown IDs.
	NamesByID map[int64]string
}

func NewListOrganizationNamesUsecase(deps ListOrganizationNamesDeps) *ListOrganizationNamesUsecase {
	return &ListOrganizationNamesUsecase{deps: deps}
}

func (u *ListOrganizationNamesUsecase) Run(ctx context.Context, input ListOrganizationNamesInput) (_ ListOrganizationNamesOutput, err error) {
	defer derrors.Wrap(&err, "organization.ListOrganizationNamesUsecase.Run")
	names, err := u.deps.NameHistoryPort.NamesOf(ctx, input.OrganizationIDs)
	if err != nil {
		return ListOrganizationNamesOutput{}, err
	}
	return ListOrganizationNamesOutput{NamesByID: names}, nil
}
