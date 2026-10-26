package session

import (
	"context"
	"errors"
	"time"
)

// トークンを確かめたときのエラー
var (
	ErrTokenMissing  = errors.New("トークンがありません")
	ErrTokenInvalid  = errors.New("トークンが正しくありません")
	ErrTokenExpired  = errors.New("トークンの期限が切れています")
	ErrTokenAudience = errors.New("トークンの宛先（aud）が違います")
)

// TokenCodec は、1 つの種類のトークン（アクセストークン・リフレッシュトークン）に署名し、確かめる。
type TokenCodec interface {
	// Encode は claims に署名する。発行・期限の時刻や jti は Encode が加える。
	Encode(ctx context.Context, claims map[string]any) (string, error)
	// Decode は、署名と期限を確かめて中身を返す。audience が空でなければ aud も確かめる。
	Decode(ctx context.Context, raw, audience string) (map[string]any, error)
	// Peek は、署名も期限も確かめずに中身を読む（サインアウトで、無効にするセッションを知るため）。
	Peek(raw string) (map[string]any, error)
	// Lifetime はトークンの有効期間。
	Lifetime() time.Duration
}

// RefreshClaims は、リフレッシュトークンの中身。
func RefreshClaims(s RefreshSession) map[string]any {
	return map[string]any{"id": int64(s.AccountID), "key": s.Key}
}

// ParseRefreshClaims は、リフレッシュトークンの中身から、セッションを区別する値を読む。
func ParseRefreshClaims(c map[string]any) (accountID int64, key string, ok bool) {
	id, okID := Int64Claim(c, "id")
	key, okKey := c["key"].(string)
	return id, key, okID && okKey
}

// Int64Claim は、トークンの中身の数値を読む（JSON の数値は float64 になる）。
func Int64Claim(c map[string]any, name string) (int64, bool) {
	switch v := c[name].(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}
