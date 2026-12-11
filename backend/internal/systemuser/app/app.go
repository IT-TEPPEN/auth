// Package app is the public entry point of the system user context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/usecase"
)

// Ports

type (
	TransactorPort    = port.TransactorPort
	AuditLogPort      = port.AuditLogPort
	AccountStatusPort = port.AccountStatusPort
)

// Use cases

type (
	Service         = usecase.Service
	Deps            = usecase.Deps
	Detail          = usecase.Detail
	ListQuery       = usecase.ListQuery
	AccessKeyInput  = usecase.AccessKeyInput
	IssuedAccessKey = usecase.IssuedAccessKey
)

func NewService(deps Deps) *Service { return usecase.NewService(deps) }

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
