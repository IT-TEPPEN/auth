// Package domain は、session コンテキスト（サインイン状態: トークンとリフレッシュセッション）のドメインの、外に公開する入り口。
//
// 中身は domain/internal の下にあり、Go の internal の決まりで、domain の外からは直接 import できない。
//
//	internal/value       値オブジェクト（アカウントの ID、セッションを区別する値、トークンの宛先）
//	internal/model       リフレッシュセッション、トークンの持ち主（読み取り用の値）、トークンのエラー
//	internal/claims      トークンの中身の決まり
//	internal/repository  リポジトリのインターフェース
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/claims"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// ---- 値オブジェクト（internal/value） ----

type (
	AccountID  = value.AccountID
	SessionKey = value.SessionKey
	Audience   = value.Audience
)

// 値の誤り
var (
	ErrInvalidAccountID  = value.ErrInvalidAccountID
	ErrInvalidSessionKey = value.ErrInvalidSessionKey
	ErrInvalidAudience   = value.ErrInvalidAudience
)

// NewAccountID は ID を確かめて作る（1 以上）。
func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

// NewSessionKey は、セッションを区別する値を確かめて作る（空は不可）。
func NewSessionKey(s string) (SessionKey, error) { return value.NewSessionKey(s) }

// NewAudience は、トークンの宛先を確かめて作る（空は不可）。
func NewAudience(s string) (Audience, error) { return value.NewAudience(s) }

// DefaultAudience は、このアプリ自身のトークンの宛先。
func DefaultAudience() Audience { return value.DefaultAudience() }

// ---- モデル（internal/model） ----

type (
	RefreshSessionID = model.RefreshSessionID
	RefreshSession   = model.RefreshSession
	Subject          = model.Subject
	SubjectProfile   = model.SubjectProfile
	Organization     = model.Organization
)

// トークンを確かめたときのエラー
var (
	ErrTokenMissing  = model.ErrTokenMissing
	ErrTokenInvalid  = model.ErrTokenInvalid
	ErrTokenExpired  = model.ErrTokenExpired
	ErrTokenAudience = model.ErrTokenAudience
)

// ErrInvalidRefreshSessionID は、セッションを特定する値が揃っていない。
var ErrInvalidRefreshSessionID = model.ErrInvalidRefreshSessionID

// NewRefreshSessionID は、セッションを特定する値の組を作る。
func NewRefreshSessionID(account AccountID, key SessionKey, audience Audience) (RefreshSessionID, error) {
	return model.NewRefreshSessionID(account, key, audience)
}

// NewRefreshSession はセッションを作る。
func NewRefreshSession(id RefreshSessionID, expiresAt time.Time) (RefreshSession, error) {
	return model.NewRefreshSession(id, expiresAt)
}

// ---- トークンの中身（internal/claims） ----

// AccessClaims は、アクセストークンの中身。
func AccessClaims(s Subject, audience Audience) map[string]any {
	return claims.AccessClaims(s, audience)
}

// RefreshClaims は、リフレッシュトークンの中身。
func RefreshClaims(s RefreshSession) map[string]any { return claims.RefreshClaims(s) }

// ParseRefreshClaims は、リフレッシュトークンの中身から、セッションを特定する値の組を作る。
func ParseRefreshClaims(c map[string]any, audience Audience) (RefreshSessionID, bool) {
	return claims.ParseRefreshClaims(c, audience)
}

// Int64Claim は、トークンの中身の数値を読む。
func Int64Claim(c map[string]any, name string) (int64, bool) { return claims.Int64Claim(c, name) }

// ---- リポジトリ（internal/repository） ----

type Repository = repository.Repository
