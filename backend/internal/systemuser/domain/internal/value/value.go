// Package value holds the system user value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrInvalidID = errors.New("システムユーザーの ID が正しくありません")

// IDPrefix and IDRandomLength give IDs of "sysuser-" and 8 letters or digits.
const (
	IDPrefix       = "sysuser-"
	IDRandomLength = 8
	idMaxLength    = 64
)

// ID is "sysuser-" followed by letters or digits. IDs are issued by the repository.
type ID struct{ value string }

func NewID(s string) (ID, error) {
	rest, ok := strings.CutPrefix(s, IDPrefix)
	if !ok || rest == "" || len(s) > idMaxLength || !alphanumeric(rest) {
		return ID{}, ErrInvalidID
	}
	return ID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreID(s string) ID { return ID{value: s} }

func (id ID) String() string { return id.value }

func (id ID) IsZero() bool { return id.value == "" }

var ErrInvalidAccountID = errors.New("アカウントの ID が正しくありません")

// AccountID refers to an account of the account context (the owner or a manager).
type AccountID struct{ value int64 }

func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAccountID(v int64) AccountID { return AccountID{value: v} }

func (id AccountID) Int64() int64 { return id.value }

func (id AccountID) IsZero() bool { return id.value <= 0 }

const (
	NameMinLength = 1
	NameMaxLength = 64
)

// Name is 1-64 characters (not bytes). It is unique among the app's system users that are not
// deleted; the repository checks that.
type Name struct{ value string }

func NewName(s string) (Name, error) {
	switch n := utf8.RuneCountInString(s); {
	case n < NameMinLength:
		return Name{}, &ValidationError{Field: "name", Kind: KindTooShort, Limit: NameMinLength}
	case n > NameMaxLength:
		return Name{}, &ValidationError{Field: "name", Kind: KindTooLong, Limit: NameMaxLength}
	}
	return Name{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreName(s string) Name { return Name{value: s} }

func (n Name) String() string { return n.value }

func (n Name) IsZero() bool { return n.value == "" }

var ErrInvalidAppID = errors.New("アプリの ID が正しくありません")

// AppID refers to an app of the client context, which checks its form; here it only has to be present.
type AppID struct{ value string }

func NewAppID(s string) (AppID, error) {
	if s == "" {
		return AppID{}, ErrInvalidAppID
	}
	return AppID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAppID(s string) AppID { return AppID{value: s} }

func (id AppID) String() string { return id.value }

func (id AppID) IsZero() bool { return id.value == "" }

func alphanumeric(s string) bool {
	for _, r := range s {
		if !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9') {
			return false
		}
	}
	return true
}
