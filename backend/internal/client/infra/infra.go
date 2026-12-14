// Package infra is the public entry point of the client context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/client/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type (
	PostgresAPIRepository = postgres.PostgresAPIRepository
	AuditLogWriter        = postgres.AuditLogWriter
)

func NewPostgresAPIRepository(db *database.DB, auditLog AuditLogWriter) *PostgresAPIRepository {
	return postgres.NewPostgresAPIRepository(db, auditLog)
}
