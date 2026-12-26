// Package infra is the public entry point of the session context's infrastructure layer.
package infra

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/signingkey"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/token"
)

// Tokens (internal/token)

type (
	Purpose = token.Purpose
	Keys    = token.Keys
	Manager = token.Manager
)

const (
	AccessToken  = token.AccessToken
	RefreshToken = token.RefreshToken
)

// lifespan is how long a key signs; tokenLifetime is how long its tokens stay valid.
func NewKeys(pool *pgxpool.Pool, purpose Purpose, lifespan, tokenLifetime time.Duration) *Keys {
	return token.NewKeys(pool, purpose, lifespan, tokenLifetime)
}

func NewManager(keys *Keys, issuer string, lifetime time.Duration) *Manager {
	return token.NewManager(keys, issuer, lifetime)
}

func DeleteExpiredKeys(ctx context.Context, pool *pgxpool.Pool) error {
	return token.DeleteExpiredKeys(ctx, pool)
}

// Repositories (internal/postgres)

type (
	PostgresRefreshSessionRepository = postgres.PostgresRefreshSessionRepository
	AuditLogWriter                   = postgres.AuditLogWriter
)

func NewPostgresRefreshSessionRepository(db *database.DB, auditLog AuditLogWriter) *PostgresRefreshSessionRepository {
	return postgres.NewPostgresRefreshSessionRepository(db, auditLog)
}

// Standard-format signing keys (internal/signingkey)

type (
	PostgresSigningKeyRepository = signingkey.PostgresSigningKeyRepository
	LoadedKeys                   = token.LoadedKeys
	StandardAccessTokens         = token.StandardAccessTokens
)

// envelope seals the private halves of new keys and opens them to sign. Without it, keys can be
// revoked and rotated but not made.
func NewPostgresSigningKeyRepository(db *database.DB, envelope *kms.Envelope, auditLog AuditLogWriter) *PostgresSigningKeyRepository {
	return signingkey.NewPostgresSigningKeyRepository(db, envelope, auditLog)
}

// now is nil outside tests.
func NewLoadedKeys(repository *PostgresSigningKeyRepository, purpose domain.KeyPurpose, now func() time.Time) *LoadedKeys {
	return token.NewLoadedKeys(repository, purpose, now)
}

func NewStandardAccessTokens(keys *LoadedKeys, issuer string) (*StandardAccessTokens, error) {
	return token.NewStandardAccessTokens(keys, issuer)
}
