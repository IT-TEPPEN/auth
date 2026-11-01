// Package infra は、session コンテキストのインフラ層（ポートとリポジトリの実装）の、外に公開する入り口。
//
//	internal/token     JWT（RS256）の署名鍵、トークンの発行・検証、JWKS
//	internal/postgres  リフレッシュセッションのリポジトリ
package infra

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/postgres"
	"github.com/IT-TEPPEN/auth/internal/session/infra/internal/token"
)

// ---- トークン（internal/token） ----

type (
	// Purpose は署名鍵の用途。
	Purpose = token.Purpose
	// Keys は、1 つの用途の署名鍵（app.KeySet の実装）。
	Keys = token.Keys
	// Manager は、1 つの種類のトークンの発行・検証（app.TokenCodec の実装）。
	Manager = token.Manager
)

// 署名鍵の用途
const (
	AccessToken  = token.AccessToken
	RefreshToken = token.RefreshToken
)

// NewKeys は署名鍵を作る。lifespan は作り直すまでの期間、tokenLifetime はトークンの有効期間。
func NewKeys(pool *pgxpool.Pool, purpose Purpose, lifespan, tokenLifetime time.Duration) *Keys {
	return token.NewKeys(pool, purpose, lifespan, tokenLifetime)
}

// NewManager はトークンの発行・検証を作る。
func NewManager(keys *Keys, issuer string, lifetime time.Duration) *Manager {
	return token.NewManager(keys, issuer, lifetime)
}

// DeleteExpiredKeys は、期限切れの公開鍵を消す（起動時の掃除）。
func DeleteExpiredKeys(ctx context.Context, pool *pgxpool.Pool) error {
	return token.DeleteExpiredKeys(ctx, pool)
}

// ---- リポジトリ（internal/postgres） ----

// Sessions はリフレッシュセッションのリポジトリ。
type Sessions = postgres.Sessions

// NewSessions は Sessions を作る。
func NewSessions(db *database.DB) *Sessions { return postgres.NewSessions(db) }
