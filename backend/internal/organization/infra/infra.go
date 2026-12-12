// Package infra is the public entry point of the organization context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/organization/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type (
	PostgresOrganizationRepository = postgres.PostgresOrganizationRepository
	PostgresNameHistory            = postgres.PostgresNameHistory
	AuditLogWriter                 = postgres.AuditLogWriter
)

func NewPostgresOrganizationRepository(db *database.DB, auditLog AuditLogWriter) *PostgresOrganizationRepository {
	return postgres.NewPostgresOrganizationRepository(db, auditLog)
}

func NewPostgresNameHistory(db *database.DB) *PostgresNameHistory {
	return postgres.NewPostgresNameHistory(db)
}
