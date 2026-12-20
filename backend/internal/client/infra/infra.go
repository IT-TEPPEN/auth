// Package infra is the public entry point of the client context's infrastructure layer.
package infra

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/infra/internal/assertion"
	"github.com/IT-TEPPEN/auth/internal/client/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

type (
	PostgresAPIRepository   = postgres.PostgresAPIRepository
	PostgresAppRepository   = postgres.PostgresAppRepository
	PostgresGrantRepository = postgres.PostgresGrantRepository
	AuditLogWriter          = postgres.AuditLogWriter
)

func NewPostgresAPIRepository(db *database.DB, auditLog AuditLogWriter) *PostgresAPIRepository {
	return postgres.NewPostgresAPIRepository(db, auditLog)
}

func NewPostgresAppRepository(db *database.DB, auditLog AuditLogWriter) *PostgresAppRepository {
	return postgres.NewPostgresAppRepository(db, auditLog)
}

func NewPostgresGrantRepository(db *database.DB, auditLog AuditLogWriter) *PostgresGrantRepository {
	return postgres.NewPostgresGrantRepository(db, auditLog)
}

type JWTClientAssertions = assertion.JWTClientAssertions

// NewJWTClientAssertions accepts assertions addressed to ISSUER_URL or its endpoints; now defaults to time.Now.
func NewJWTClientAssertions(issuer domain.IssuerURL, now func() time.Time) *JWTClientAssertions {
	return assertion.NewJWTClientAssertions(issuer, now)
}
