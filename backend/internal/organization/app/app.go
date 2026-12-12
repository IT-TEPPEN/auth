// Package app is the public entry point of the organization context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Ports (implemented by infra and cmd/server)

type (
	Names            = port.Names
	NameHistoryPort  = port.NameHistoryPort
	Member           = port.Member
	MemberReaderPort = port.MemberReaderPort
)

// Use cases

type (
	ListOrganizationsUsecase = usecase.ListOrganizationsUsecase
	ListOrganizationsDeps    = usecase.ListOrganizationsDeps
	ListOrganizationsOutput  = usecase.ListOrganizationsOutput

	GetOrganizationUsecase = usecase.GetOrganizationUsecase
	GetOrganizationDeps    = usecase.GetOrganizationDeps
	GetOrganizationInput   = usecase.GetOrganizationInput
	GetOrganizationOutput  = usecase.GetOrganizationOutput

	ListParentOrganizationsUsecase = usecase.ListParentOrganizationsUsecase
	ListParentOrganizationsDeps    = usecase.ListParentOrganizationsDeps
	ListParentOrganizationsInput   = usecase.ListParentOrganizationsInput
	ListParentOrganizationsOutput  = usecase.ListParentOrganizationsOutput

	ListChildOrganizationsUsecase = usecase.ListChildOrganizationsUsecase
	ListChildOrganizationsDeps    = usecase.ListChildOrganizationsDeps
	ListChildOrganizationsInput   = usecase.ListChildOrganizationsInput
	ListChildOrganizationsOutput  = usecase.ListChildOrganizationsOutput

	AddOrganizationUsecase = usecase.AddOrganizationUsecase
	AddOrganizationDeps    = usecase.AddOrganizationDeps
	AddOrganizationInput   = usecase.AddOrganizationInput
	AddOrganizationOutput  = usecase.AddOrganizationOutput

	RemoveOrganizationUsecase = usecase.RemoveOrganizationUsecase
	RemoveOrganizationDeps    = usecase.RemoveOrganizationDeps
	RemoveOrganizationInput   = usecase.RemoveOrganizationInput

	CheckOrganizationExistsUsecase = usecase.CheckOrganizationExistsUsecase
	CheckOrganizationExistsDeps    = usecase.CheckOrganizationExistsDeps
	CheckOrganizationExistsInput   = usecase.CheckOrganizationExistsInput
	CheckOrganizationExistsOutput  = usecase.CheckOrganizationExistsOutput

	GetOrganizationNamesUsecase = usecase.GetOrganizationNamesUsecase
	GetOrganizationNamesDeps    = usecase.GetOrganizationNamesDeps
	GetOrganizationNamesInput   = usecase.GetOrganizationNamesInput
	GetOrganizationNamesOutput  = usecase.GetOrganizationNamesOutput

	ListOrganizationNamesUsecase = usecase.ListOrganizationNamesUsecase
	ListOrganizationNamesDeps    = usecase.ListOrganizationNamesDeps
	ListOrganizationNamesInput   = usecase.ListOrganizationNamesInput
	ListOrganizationNamesOutput  = usecase.ListOrganizationNamesOutput
)

func NewListOrganizationsUsecase(deps ListOrganizationsDeps) *ListOrganizationsUsecase {
	return usecase.NewListOrganizationsUsecase(deps)
}

func NewGetOrganizationUsecase(deps GetOrganizationDeps) *GetOrganizationUsecase {
	return usecase.NewGetOrganizationUsecase(deps)
}

func NewListParentOrganizationsUsecase(deps ListParentOrganizationsDeps) *ListParentOrganizationsUsecase {
	return usecase.NewListParentOrganizationsUsecase(deps)
}

func NewListChildOrganizationsUsecase(deps ListChildOrganizationsDeps) *ListChildOrganizationsUsecase {
	return usecase.NewListChildOrganizationsUsecase(deps)
}

func NewAddOrganizationUsecase(deps AddOrganizationDeps) *AddOrganizationUsecase {
	return usecase.NewAddOrganizationUsecase(deps)
}

func NewRemoveOrganizationUsecase(deps RemoveOrganizationDeps) *RemoveOrganizationUsecase {
	return usecase.NewRemoveOrganizationUsecase(deps)
}

func NewCheckOrganizationExistsUsecase(deps CheckOrganizationExistsDeps) *CheckOrganizationExistsUsecase {
	return usecase.NewCheckOrganizationExistsUsecase(deps)
}

func NewGetOrganizationNamesUsecase(deps GetOrganizationNamesDeps) *GetOrganizationNamesUsecase {
	return usecase.NewGetOrganizationNamesUsecase(deps)
}

func NewListOrganizationNamesUsecase(deps ListOrganizationNamesDeps) *ListOrganizationNamesUsecase {
	return usecase.NewListOrganizationNamesUsecase(deps)
}

func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }

// Errors

var (
	ErrNotAllowedAdd    = usecase.ErrNotAllowedAdd
	ErrNotAllowedRemove = usecase.ErrNotAllowedRemove
)
