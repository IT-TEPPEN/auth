// Package infra is the public entry point of the vault context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/vault/infra/internal/postgres"
)

type (
	PostgresItemRepository = postgres.PostgresItemRepository
	AuditLogWriter         = postgres.AuditLogWriter
)

func NewPostgresItemRepository(db *database.DB, envelope *kms.Envelope, auditLog AuditLogWriter) *PostgresItemRepository {
	return postgres.NewPostgresItemRepository(db, envelope, auditLog)
}
