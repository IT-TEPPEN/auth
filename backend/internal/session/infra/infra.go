// Package infra is the public entry point of the session context's infrastructure layer.
package infra

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/standardtoken"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/token"
)

// Legacy-format tokens (internal/token)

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
	PostgresSignInRepository         = postgres.PostgresSignInRepository

	PostgresAuthorizationRequestRepository = postgres.PostgresAuthorizationRequestRepository
	PostgresRefreshTokenRepository         = postgres.PostgresRefreshTokenRepository
	PostgresIssuedAccessTokenRepository    = postgres.PostgresIssuedAccessTokenRepository
	PostgresTemporaryTokenRepository       = postgres.PostgresTemporaryTokenRepository
)

func NewPostgresAuthorizationRequestRepository(db *database.DB) *PostgresAuthorizationRequestRepository {
	return postgres.NewPostgresAuthorizationRequestRepository(db)
}

func NewPostgresIssuedAccessTokenRepository(db *database.DB) *PostgresIssuedAccessTokenRepository {
	return postgres.NewPostgresIssuedAccessTokenRepository(db)
}

func NewPostgresTemporaryTokenRepository(db *database.DB) *PostgresTemporaryTokenRepository {
	return postgres.NewPostgresTemporaryTokenRepository(db)
}

func NewPostgresRefreshTokenRepository(db *database.DB) *PostgresRefreshTokenRepository {
	return postgres.NewPostgresRefreshTokenRepository(db)
}

func NewPostgresSignInRepository(db *database.DB) *PostgresSignInRepository {
	return postgres.NewPostgresSignInRepository(db)
}

func NewPostgresRefreshSessionRepository(db *database.DB, auditLog audit.Log) *PostgresRefreshSessionRepository {
	return postgres.NewPostgresRefreshSessionRepository(db, auditLog)
}

// Standard-format tokens and their keys (internal/standardtoken)

type (
	PostgresSigningKeyRepository = standardtoken.PostgresSigningKeyRepository
	SigningKeyCache              = standardtoken.SigningKeyCache
	StandardAccessTokens         = standardtoken.StandardAccessTokens
	IDTokens                     = standardtoken.IDTokens
)

// envelope seals the private halves of new keys and opens them to sign. Without it, keys can be
// revoked and rotated but not made.
func NewPostgresSigningKeyRepository(db *database.DB, envelope *kms.Envelope, auditLog audit.Log) *PostgresSigningKeyRepository {
	return standardtoken.NewPostgresSigningKeyRepository(db, envelope, auditLog)
}

// now is nil outside tests.
func NewSigningKeyCache(repository *PostgresSigningKeyRepository, purpose domain.KeyPurpose, now func() time.Time) *SigningKeyCache {
	return standardtoken.NewSigningKeyCache(repository, purpose, now)
}

func NewIDTokens(keys *SigningKeyCache, issuer string) (*IDTokens, error) {
	return standardtoken.NewIDTokens(keys, issuer)
}

func NewStandardAccessTokens(keys *SigningKeyCache, issuer string) (*StandardAccessTokens, error) {
	return standardtoken.NewStandardAccessTokens(keys, issuer)
}
