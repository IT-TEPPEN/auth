package domain

import "errors"

// トークンを確かめたときのエラー
var (
	ErrTokenMissing  = errors.New("トークンがありません")
	ErrTokenInvalid  = errors.New("トークンが正しくありません")
	ErrTokenExpired  = errors.New("トークンの期限が切れています")
	ErrTokenAudience = errors.New("トークンの宛先（aud）が違います")
)

// RefreshClaims は、リフレッシュトークンの中身。
func RefreshClaims(s RefreshSession) map[string]any {
	return map[string]any{"id": int64(s.accountID), "key": s.key}
}

// ParseRefreshClaims は、リフレッシュトークンの中身から、セッションを区別する値を読む。
func ParseRefreshClaims(c map[string]any) (id AccountID, key string, ok bool) {
	n, okID := Int64Claim(c, "id")
	key, okKey := c["key"].(string)
	return AccountID(n), key, okID && okKey && n > 0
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
