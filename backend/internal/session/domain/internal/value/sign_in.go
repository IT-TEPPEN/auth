package value

import (
	"errors"
	"strings"
)

var (
	ErrInvalidSignInID      = errors.New("サインインの ID が正しくありません")
	ErrInvalidSignInKeyHash = errors.New("サインインの Cookie のハッシュが正しくありません")
)

// SignInID names a sign-in in the database; authorization codes and refresh tokens will refer to it
// (ADR-027 §1). The browser holds a different value, the sign-in key.
type SignInID struct{ value string }

func NewSignInID(s string) (SignInID, error) {
	if s == "" || len(s) > 64 {
		return SignInID{}, ErrInvalidSignInID
	}
	return SignInID{value: s}, nil
}

func (id SignInID) String() string { return id.value }

func (id SignInID) IsZero() bool { return id.value == "" }

// SignInKeyHash is the SHA-256 hex of the sign-in cookie's value, kept instead of the value.
type SignInKeyHash struct{ value string }

func NewSignInKeyHash(s string) (SignInKeyHash, error) {
	if len(s) != 64 || strings.Trim(s, "0123456789abcdef") != "" {
		return SignInKeyHash{}, ErrInvalidSignInKeyHash
	}
	return SignInKeyHash{value: s}, nil
}

func (h SignInKeyHash) String() string { return h.value }

// SignInMethod is how the user proved who they are: the ID token's amr (ADR-010 §2).
type SignInMethod struct{ value string }

// PasswordSignIn is the only method for now.
var PasswordSignIn = SignInMethod{value: "pwd"}

var ErrUnknownSignInMethod = errors.New("サインインの方法が正しくありません")

func ParseSignInMethod(s string) (SignInMethod, error) {
	if s == PasswordSignIn.value {
		return PasswordSignIn, nil
	}
	return SignInMethod{}, ErrUnknownSignInMethod
}

func (m SignInMethod) String() string { return m.value }
