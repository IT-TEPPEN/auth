// Package domain is the public entry point of the audit context's domain layer.
package domain

import (
	"github.com/IT-TEPPEN/auth/internal/audit/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/audit/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/audit/domain/internal/value"
)

type (
	Filter               = value.Filter
	ActorType            = value.ActorType
	Result               = value.Result
	Entry                = model.Entry
	AuditEventRepository = repository.AuditEventRepository
)

var (
	ErrUnknownActorType = value.ErrUnknownActorType
	ErrUnknownResult    = value.ErrUnknownResult
)

func ParseActorType(s string) (ActorType, error) { return value.ParseActorType(s) }

func ParseResult(s string) (Result, error) { return value.ParseResult(s) }
