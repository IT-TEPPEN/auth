// Package app is the public entry point of the system user context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/usecase"
)

// Ports

type (
	Transactor = port.Transactor
	AuditLog   = port.AuditLog
	Accounts   = port.Accounts
)

// Use cases

type (
	Service         = usecase.Service
	Deps            = usecase.Deps
	Actor           = usecase.Actor
	Detail          = usecase.Detail
	ListQuery       = usecase.ListQuery
	AccessKeyInput  = usecase.AccessKeyInput
	IssuedAccessKey = usecase.IssuedAccessKey
)

func NewService(d Deps) *Service { return usecase.NewService(d) }

// Errors

var (
	ErrNotFound            = usecase.ErrNotFound
	ErrNotAllowedUpdate    = usecase.ErrNotAllowedUpdate
	ErrNotAllowedDelete    = usecase.ErrNotAllowedDelete
	ErrNotAllowedIssueKey  = usecase.ErrNotAllowedIssueKey
	ErrNotAllowedRemoveKey = usecase.ErrNotAllowedRemoveKey
	ErrNotAllowedUpdateKey = usecase.ErrNotAllowedUpdateKey
	ErrManagerNotFound     = usecase.ErrManagerNotFound
	ErrNoActiveManagerLeft = usecase.ErrNoActiveManagerLeft
)
