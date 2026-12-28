// Package infra is the public entry point of the group context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/group/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type (
	PostgresGroupRepository = postgres.PostgresGroupRepository
)

func NewPostgresGroupRepository(db *database.DB, auditLog audit.Log) *PostgresGroupRepository {
	return postgres.NewPostgresGroupRepository(db, auditLog)
}
