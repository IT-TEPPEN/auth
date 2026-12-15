// Package infra is the public entry point of the group context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/group/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type (
	PostgresGroupRepository = postgres.PostgresGroupRepository
	AuditLogWriter          = postgres.AuditLogWriter
)

func NewPostgresGroupRepository(db *database.DB, auditLog AuditLogWriter) *PostgresGroupRepository {
	return postgres.NewPostgresGroupRepository(db, auditLog)
}
