// Package infra is the public entry point of the system user context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/systemuser/infra/internal/postgres"
)

type PostgresSystemUserRepository = postgres.PostgresSystemUserRepository

func NewPostgresSystemUserRepository(db *database.DB) *PostgresSystemUserRepository {
	return postgres.NewPostgresSystemUserRepository(db)
}
