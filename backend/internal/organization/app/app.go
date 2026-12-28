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

	CheckOrganizationExistsInternalUsecase = usecase.CheckOrganizationExistsInternalUsecase
	CheckOrganizationExistsInternalDeps    = usecase.CheckOrganizationExistsInternalDeps
	CheckOrganizationExistsInternalInput   = usecase.CheckOrganizationExistsInternalInput
	CheckOrganizationExistsInternalOutput  = usecase.CheckOrganizationExistsInternalOutput

	GetOrganizationNamesInternalUsecase = usecase.GetOrganizationNamesInternalUsecase
	GetOrganizationNamesInternalDeps    = usecase.GetOrganizationNamesInternalDeps
	GetOrganizationNamesInternalInput   = usecase.GetOrganizationNamesInternalInput
	GetOrganizationNamesInternalOutput  = usecase.GetOrganizationNamesInternalOutput

	ListOrganizationNamesInternalUsecase = usecase.ListOrganizationNamesInternalUsecase
	ListOrganizationNamesInternalDeps    = usecase.ListOrganizationNamesInternalDeps
	ListOrganizationNamesInternalInput   = usecase.ListOrganizationNamesInternalInput
	ListOrganizationNamesInternalOutput  = usecase.ListOrganizationNamesInternalOutput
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

func NewCheckOrganizationExistsInternalUsecase(deps CheckOrganizationExistsInternalDeps) *CheckOrganizationExistsInternalUsecase {
	return usecase.NewCheckOrganizationExistsInternalUsecase(deps)
}

func NewGetOrganizationNamesInternalUsecase(deps GetOrganizationNamesInternalDeps) *GetOrganizationNamesInternalUsecase {
	return usecase.NewGetOrganizationNamesInternalUsecase(deps)
}

func NewListOrganizationNamesInternalUsecase(deps ListOrganizationNamesInternalDeps) *ListOrganizationNamesInternalUsecase {
	return usecase.NewListOrganizationNamesInternalUsecase(deps)
}

func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }

// Errors

var (
	ErrNotAllowedAdd    = usecase.ErrNotAllowedAdd
	ErrNotAllowedRemove = usecase.ErrNotAllowedRemove
)
