// Package app is the public entry point of the audit context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/audit/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/audit/app/internal/usecase"
)

// Ports (implemented by infra and cmd/server)

type (
	AuditLog      = port.AuditLog
	User          = port.User
	UserDirectory = port.UserDirectory
)

// Use cases

type (
	Service = usecase.Service
	Deps    = usecase.Deps
	Actor   = usecase.Actor
	Event   = usecase.Event
	Page    = usecase.Page
)

const (
	PageSize    = usecase.PageSize
	ExportLimit = usecase.ExportLimit
)

func NewService(d Deps) *Service { return usecase.NewService(d) }

// Errors

var (
	ErrNotAllowedList   = usecase.ErrNotAllowedList
	ErrNotAllowedExport = usecase.ErrNotAllowedExport
	ErrInvalidPeriod    = usecase.ErrInvalidPeriod
	ErrTooManyToExport  = usecase.ErrTooManyToExport
)
