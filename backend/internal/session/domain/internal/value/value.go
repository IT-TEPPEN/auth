// Package value holds the session value objects. It must not import other packages under domain/internal.
// A zero value can still be declared in Go, so receivers check IsZero.
package value

import "errors"

var (
	ErrInvalidAccountID  = errors.New("アカウントの ID が正しくありません")
	ErrInvalidSessionKey = errors.New("セッションを区別する値が正しくありません")
	ErrInvalidAudience   = errors.New("トークンの宛先が正しくありません")
)

// AccountID refers to an account in the account context. Always >= 1.
type AccountID struct{ value int64 }

func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

func (id AccountID) Int64() int64 { return id.value }

func (id AccountID) IsZero() bool { return id.value <= 0 }

// SessionKey tells apart the refresh sessions of one account. It is stored in the refresh token.
type SessionKey struct{ value string }

func NewSessionKey(s string) (SessionKey, error) {
	if s == "" {
		return SessionKey{}, ErrInvalidSessionKey
	}
	return SessionKey{value: s}, nil
}

func (k SessionKey) String() string { return k.value }

func (k SessionKey) IsZero() bool { return k.value == "" }

// Audience is the aud claim: this application or another application that uses the token.
type Audience struct{ value string }

// Same value as the Python version.
const defaultAudience = "authentication"

func DefaultAudience() Audience { return Audience{value: defaultAudience} }

func NewAudience(s string) (Audience, error) {
	if s == "" {
		return Audience{}, ErrInvalidAudience
	}
	return Audience{value: s}, nil
}

func (a Audience) String() string { return a.value }

func (a Audience) IsZero() bool { return a.value == "" }
