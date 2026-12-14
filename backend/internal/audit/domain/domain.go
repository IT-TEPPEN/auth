// Package domain is the public entry point of the audit context's domain layer.
package domain

import (
	"github.com/IT-TEPPEN/auth/internal/audit/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/audit/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/audit/domain/internal/value"
)

type (
	Filter               = value.Filter
	Entry                = model.Entry
	AuditEventRepository = repository.AuditEventRepository
)
