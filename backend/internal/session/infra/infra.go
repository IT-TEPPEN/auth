// Package infra is the public entry point of the session context's infrastructure layer.
package infra

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/signingkey"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/token"
)

// Tokens (internal/token)

type (
	Purpose              = token.Purpose
	Keys                 = token.Keys
	Manager              = token.Manager
	StandardAccessTokens = token.StandardAccessTokens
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

// issuer is ISSUER_URL.
func NewStandardAccessTokens(keys app.StandardKeys, issuer string) (*StandardAccessTokens, error) {
	return token.NewStandardAccessTokens(keys, issuer)
}

func DeleteExpiredKeys(ctx context.Context, pool *pgxpool.Pool) error {
	return token.DeleteExpiredKeys(ctx, pool)
}

// Repositories (internal/postgres)

type (
	Sessions        = postgres.Sessions
	TemporaryTokens = postgres.TemporaryTokens
)

func NewSessions(db *database.DB) *Sessions { return postgres.NewSessions(db) }

func NewTemporaryTokens(db *database.DB) *TemporaryTokens { return postgres.NewTemporaryTokens(db) }

// Standard-format signing keys (internal/signingkey)

type (
	SigningKeys     = signingkey.Keys
	SigningKeyPairs = signingkey.Pairs
)

func NewSigningKeys(db *database.DB) *SigningKeys { return signingkey.NewKeys(db) }

func NewSigningKeyPairs(db *database.DB, envelope *kms.Envelope) *SigningKeyPairs {
	return signingkey.NewPairs(db, envelope)
}
