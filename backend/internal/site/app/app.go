// Package app is the public entry point of the site context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/usecase"
)

// Ports (implemented by infra, the audit context and platform/database)

type (
	Transactor = port.Transactor
	AuditLog   = port.AuditLog
	PageReader = port.PageReader
)

// Use cases

type (
	Service = usecase.Service
	Deps    = usecase.Deps
	Actor   = usecase.Actor
)

func NewService(d Deps) *Service { return usecase.NewService(d) }

// Errors

var (
	ErrNotAllowedAdd    = usecase.ErrNotAllowedAdd
	ErrNotAllowedDelete = usecase.ErrNotAllowedDelete
	ErrNotFound         = usecase.ErrNotFound
	ErrNotRegistered    = usecase.ErrNotRegistered
	ErrPageUnavailable  = usecase.ErrPageUnavailable
)
