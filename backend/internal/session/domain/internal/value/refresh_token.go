package value

import (
	"errors"
	"strings"
)

var (
	ErrInvalidRefreshTokenID   = errors.New("リフレッシュトークンの ID が正しくありません")
	ErrInvalidRefreshTokenHash = errors.New("リフレッシュトークンのハッシュが正しくありません")
)

// RefreshTokenID names the refresh tokens of one grant: each use replaces the token, and they all
// share the ID.
type RefreshTokenID struct{ value string }

func NewRefreshTokenID(s string) (RefreshTokenID, error) {
	if s == "" {
		return RefreshTokenID{}, ErrInvalidRefreshTokenID
	}
	return RefreshTokenID{value: s}, nil
}

func (id RefreshTokenID) String() string { return id.value }

func (id RefreshTokenID) IsZero() bool { return id.value == "" }

// RefreshTokenHash is the SHA-256 hex of a refresh token, kept instead of the token. The token itself
// is random and means nothing to the app.
type RefreshTokenHash struct{ value string }

func NewRefreshTokenHash(s string) (RefreshTokenHash, error) {
	if len(s) != 64 || strings.Trim(s, "0123456789abcdef") != "" {
		return RefreshTokenHash{}, ErrInvalidRefreshTokenHash
	}
	return RefreshTokenHash{value: s}, nil
}

func (h RefreshTokenHash) String() string { return h.value }

func (h RefreshTokenHash) IsZero() bool { return h.value == "" }
