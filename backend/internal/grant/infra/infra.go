// Package infra is the public entry point of the grant context's infrastructure layer.
package infra

import (
	"github.com/IT-TEPPEN/auth/internal/grant/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type PostgresTokenGrantRepository = postgres.PostgresTokenGrantRepository

func NewPostgresTokenGrantRepository(db *database.DB) *PostgresTokenGrantRepository {
	return postgres.NewPostgresTokenGrantRepository(db)
}
