// Package value holds the organization value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import (
	"errors"
	"unicode/utf8"
)

var ErrInvalidID = errors.New("組織の ID が正しくありません")

// ID is issued by the repository and is always >= 1.
type ID struct{ value int64 }

func NewID(v int64) (ID, error) {
	if v <= 0 {
		return ID{}, ErrInvalidID
	}
	return ID{value: v}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreID(v int64) ID { return ID{value: v} }

func (id ID) Int64() int64 { return id.value }

func (id ID) IsZero() bool { return id.value <= 0 }

// Name lengths match the Python version.
const (
	NameMinLength = 1
	NameMaxLength = 50
)

// Name is 1-50 characters (not bytes).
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

type Kind string

const (
	KindTooShort Kind = "too_short"
	KindTooLong  Kind = "too_long"
)

// ValidationError is an invalid input value. Limit is the minimum or maximum length.
type ValidationError struct {
	Field string
	Kind  Kind
	Limit int
}

func (e *ValidationError) Error() string { return e.Field + ": " + string(e.Kind) }

var ErrInvalidAccountID = errors.New("アカウントの ID が正しくありません")

// AccountID is the account that makes a change.
type AccountID struct{ value int64 }

func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

func (id AccountID) Int64() int64 { return id.value }
