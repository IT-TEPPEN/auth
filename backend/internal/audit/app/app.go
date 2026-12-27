// Package app is the public entry point of the audit context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/audit/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/audit/app/internal/usecase"
)

// Ports (implemented by infra and cmd/server)

type (
	AuditLogPort      = port.AuditLogPort
	User              = port.User
	UserDirectoryPort = port.UserDirectoryPort
)

// Use cases

type (
	Event = usecase.Event

	ListAuditEventsUsecase = usecase.ListAuditEventsUsecase
	ListAuditEventsDeps    = usecase.ListAuditEventsDeps
	ListAuditEventsInput   = usecase.ListAuditEventsInput
	FilterInput            = usecase.FilterInput
	ListAuditEventsOutput  = usecase.ListAuditEventsOutput

	ExportAuditEventsUsecase = usecase.ExportAuditEventsUsecase
	ExportAuditEventsDeps    = usecase.ExportAuditEventsDeps
	ExportAuditEventsInput   = usecase.ExportAuditEventsInput
	ExportAuditEventsOutput  = usecase.ExportAuditEventsOutput
)

const (
	PageSize    = usecase.PageSize
	ExportLimit = usecase.ExportLimit
)

func NewListAuditEventsUsecase(deps ListAuditEventsDeps) *ListAuditEventsUsecase {
	return usecase.NewListAuditEventsUsecase(deps)
}

func NewExportAuditEventsUsecase(deps ExportAuditEventsDeps) *ExportAuditEventsUsecase {
	return usecase.NewExportAuditEventsUsecase(deps)
}

// Errors

var (
	ErrNotAllowedList   = usecase.ErrNotAllowedList
	ErrNotAllowedExport = usecase.ErrNotAllowedExport
	ErrInvalidPeriod    = usecase.ErrInvalidPeriod
	ErrTooManyToExport  = usecase.ErrTooManyToExport
)
