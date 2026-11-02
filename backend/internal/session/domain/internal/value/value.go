// Package value は、session の値オブジェクト（アカウントの ID、セッションを区別する値、トークンの宛先）をまとめる。
// domain/internal のほかのパッケージは import しない。
//
// どの値も、フィールドを非公開にし、作る関数（New...）で決まりを確かめる。
// 構造体のゼロ値（AccountID{} など）は作れてしまうので、受け取る側は IsZero で確かめる。
package value

import "errors"

// 値の誤り
var (
	ErrInvalidAccountID  = errors.New("アカウントの ID が正しくありません")
	ErrInvalidSessionKey = errors.New("セッションを区別する値が正しくありません")
	ErrInvalidAudience   = errors.New("トークンの宛先が正しくありません")
)

// AccountID は、トークンの持ち主のアカウントの ID（account コンテキストの ID の値）。1 以上。
type AccountID struct{ value int64 }

// NewAccountID は ID を確かめて作る。
func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

// Int64 は値を返す。
func (id AccountID) Int64() int64 { return id.value }

// IsZero は、ゼロ値（正しくない ID）か。
func (id AccountID) IsZero() bool { return id.value <= 0 }

// SessionKey は、同じアカウントのリフレッシュセッションを区別する値。リフレッシュトークンに入れる。
type SessionKey struct{ value string }

// NewSessionKey は値を確かめて作る（空は不可）。
func NewSessionKey(s string) (SessionKey, error) {
	if s == "" {
		return SessionKey{}, ErrInvalidSessionKey
	}
	return SessionKey{value: s}, nil
}

// String は値を返す。
func (k SessionKey) String() string { return k.value }

// IsZero は、ゼロ値（空）か。
func (k SessionKey) IsZero() bool { return k.value == "" }

// Audience は、トークンの宛先（aud）。このアプリ自身か、トークンを使う他のアプリ。
type Audience struct{ value string }

// defaultAudience は、このアプリ自身の宛先の値（Python 版と同じ）。
const defaultAudience = "authentication"

// DefaultAudience は、このアプリ自身の宛先。
func DefaultAudience() Audience { return Audience{value: defaultAudience} }

// NewAudience は値を確かめて作る（空は不可）。
func NewAudience(s string) (Audience, error) {
	if s == "" {
		return Audience{}, ErrInvalidAudience
	}
	return Audience{value: s}, nil
}

// String は値を返す。
func (a Audience) String() string { return a.value }

// IsZero は、ゼロ値（空）か。
func (a Audience) IsZero() bool { return a.value == "" }
