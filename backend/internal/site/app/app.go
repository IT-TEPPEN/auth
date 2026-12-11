// Package app is the public entry point of the site context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/usecase"
)

// Ports (implemented by infra, the audit context and platform/database)

type (
	TransactorPort = port.TransactorPort
	AuditLogPort   = port.AuditLogPort
	PageReaderPort = port.PageReaderPort
)

// Use cases

type (
	Service = usecase.Service
	Deps    = usecase.Deps
)

func NewService(deps Deps) *Service { return usecase.NewService(deps) }

// Errors

var (
	ErrNotAllowedAdd    = usecase.ErrNotAllowedAdd
	ErrNotAllowedDelete = usecase.ErrNotAllowedDelete
	ErrNotFound         = usecase.ErrNotFound
	ErrNotRegistered    = usecase.ErrNotRegistered
	ErrPageUnavailable  = usecase.ErrPageUnavailable
)
