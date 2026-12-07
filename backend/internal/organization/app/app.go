// Package app is the public entry point of the organization context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/usecase"
)

// Ports (implemented by infra and cmd/server)

type (
	Transactor   = port.Transactor
	AuditLog     = port.AuditLog
	Locker       = port.Locker
	Names        = port.Names
	NameHistory  = port.NameHistory
	Member       = port.Member
	MemberReader = port.MemberReader
)

// Use cases

type (
	Service = usecase.Service
	Deps    = usecase.Deps
	Actor   = usecase.Actor
	Detail  = usecase.Detail
)

func NewService(d Deps) *Service { return usecase.NewService(d) }

// Errors

var (
	ErrNotAllowedAdd    = usecase.ErrNotAllowedAdd
	ErrNotAllowedRemove = usecase.ErrNotAllowedRemove
)
