// Package infra is the public entry point of the audit context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/audit/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type (
	PostgresAuditLog             = postgres.PostgresAuditLog
	PostgresAuditEventRepository = postgres.PostgresAuditEventRepository
)

// NewPostgresAuditLog is the AuditLogPort of every context: cmd/server passes it to them.
func NewPostgresAuditLog(db *database.DB) *PostgresAuditLog { return postgres.NewPostgresAuditLog(db) }

func NewPostgresAuditEventRepository(db *database.DB) *PostgresAuditEventRepository {
	return postgres.NewPostgresAuditEventRepository(db)
}
