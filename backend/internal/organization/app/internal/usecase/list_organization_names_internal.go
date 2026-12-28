package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListOrganizationNamesInternalUsecase is used by the account context. Deleted organizations are included.
type ListOrganizationNamesInternalUsecase struct {
	deps ListOrganizationNamesInternalDeps
}

type ListOrganizationNamesInternalDeps struct {
	NameHistoryPort port.NameHistoryPort
}

type ListOrganizationNamesInternalInput struct {
	OrganizationIDs []int64
}

type ListOrganizationNamesInternalOutput struct {
	// NamesByID leaves out unknown IDs.
	NamesByID map[int64]string
}

func NewListOrganizationNamesInternalUsecase(deps ListOrganizationNamesInternalDeps) *ListOrganizationNamesInternalUsecase {
	return &ListOrganizationNamesInternalUsecase{deps: deps}
}

func (u *ListOrganizationNamesInternalUsecase) Run(ctx context.Context, input ListOrganizationNamesInternalInput) (_ ListOrganizationNamesInternalOutput, err error) {
	defer derrors.Wrap(&err, "organization.ListOrganizationNamesInternalUsecase.Run")
	names, err := u.deps.NameHistoryPort.NamesOf(ctx, input.OrganizationIDs)
	if err != nil {
		return ListOrganizationNamesInternalOutput{}, err
	}
	return ListOrganizationNamesInternalOutput{NamesByID: names}, nil
}
