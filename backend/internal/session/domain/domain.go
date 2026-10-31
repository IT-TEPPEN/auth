// Package domain は、session コンテキスト（サインイン状態: トークンとリフレッシュセッション）のドメインの、外に公開する入り口。
//
// 中身は domain/internal の下にあり、Go の internal の決まりで、domain の外からは直接 import できない。
//
//	internal/model       リフレッシュセッション、トークンの持ち主（読み取り用の値）、トークンのエラー
//	internal/claims      トークンの中身の決まり
//	internal/repository  リポジトリのインターフェース
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/claims"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/repository"
)

// ---- モデル（internal/model） ----

type (
	AccountID      = model.AccountID
	RefreshSession = model.RefreshSession
	Subject        = model.Subject
	SubjectProfile = model.SubjectProfile
	Organization   = model.Organization
)

// DefaultAudience は、このアプリ自身のトークンの aud。
const DefaultAudience = model.DefaultAudience

// トークンを確かめたときのエラー
var (
	ErrTokenMissing  = model.ErrTokenMissing
	ErrTokenInvalid  = model.ErrTokenInvalid
	ErrTokenExpired  = model.ErrTokenExpired
	ErrTokenAudience = model.ErrTokenAudience
)

// NewRefreshSession はセッションを作る。
func NewRefreshSession(id AccountID, key, audience string, expiresAt time.Time) (RefreshSession, error) {
	return model.NewRefreshSession(id, key, audience, expiresAt)
}

// ---- トークンの中身（internal/claims） ----

// AccessClaims は、アクセストークンの中身。
func AccessClaims(s Subject, audience string) map[string]any { return claims.AccessClaims(s, audience) }

// RefreshClaims は、リフレッシュトークンの中身。
func RefreshClaims(s RefreshSession) map[string]any { return claims.RefreshClaims(s) }

// ParseRefreshClaims は、リフレッシュトークンの中身から、セッションを区別する値を読む。
func ParseRefreshClaims(c map[string]any) (AccountID, string, bool) {
	return claims.ParseRefreshClaims(c)
}

// Int64Claim は、トークンの中身の数値を読む。
func Int64Claim(c map[string]any, name string) (int64, bool) { return claims.Int64Claim(c, name) }

// ---- リポジトリ（internal/repository） ----

type Repository = repository.Repository
