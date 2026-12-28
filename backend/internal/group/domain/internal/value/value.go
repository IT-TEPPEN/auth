// Package value holds the group context's value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var (
	ErrInvalidGroupID      = errors.New("グループの ID が正しくありません")
	ErrInvalidAccountID    = errors.New("アカウントの ID が正しくありません")
	ErrInvalidSystemUserID = errors.New("システムユーザーの ID が正しくありません")
)

// GroupIDPrefix and GroupIDRandomLength give IDs of "group-" and 8 letters or digits.
const (
	GroupIDPrefix       = "group-"
	GroupIDRandomLength = 8
	groupIDMaxLength    = 64
)

// GroupID is "group-" followed by letters or digits. IDs are issued by the repository.
type GroupID struct{ value string }

func NewGroupID(s string) (GroupID, error) {
	rest, ok := strings.CutPrefix(s, GroupIDPrefix)
	if !ok || rest == "" || len(s) > groupIDMaxLength || !alphanumeric(rest) {
		return GroupID{}, ErrInvalidGroupID
	}
	return GroupID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGroupID(s string) GroupID { return GroupID{value: s} }

func (id GroupID) String() string { return id.value }

func (id GroupID) IsZero() bool { return id.value == "" }

func alphanumeric(s string) bool {
	for _, r := range s {
		if !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9') {
			return false
		}
	}
	return true
}

// AccountID refers to an account of the account context: a manager or a member of a group.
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

// SystemUserID refers to a system user of the systemuser context (ADR-022 §4). The group context
// does not know its format.
type SystemUserID struct{ value string }

const systemUserIDMaxLength = 64

func NewSystemUserID(s string) (SystemUserID, error) {
	if s == "" || len(s) > systemUserIDMaxLength || !alphanumeric(strings.ReplaceAll(s, "-", "")) {
		return SystemUserID{}, ErrInvalidSystemUserID
	}
	return SystemUserID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSystemUserID(s string) SystemUserID { return SystemUserID{value: s} }

func (id SystemUserID) String() string { return id.value }

const GroupNameMaxLength = 100

// GroupName is what people see; it need not be unique.
type GroupName struct{ value string }

func NewGroupName(s string) (GroupName, error) {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return GroupName{}, &validation.Violation{Kind: validation.KindTooShort, Min: 1}
	case n > GroupNameMaxLength:
		return GroupName{}, &validation.Violation{Kind: validation.KindTooLong, Max: GroupNameMaxLength}
	}
	return GroupName{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGroupName(s string) GroupName { return GroupName{value: s} }

func (n GroupName) String() string { return n.value }

const DescriptionMaxLength = 500

// Description may be empty.
type Description struct{ value string }

func NewDescription(s string) (Description, error) {
	if utf8.RuneCountInString(s) > DescriptionMaxLength {
		return Description{}, &validation.Violation{Kind: validation.KindTooLong, Max: DescriptionMaxLength}
	}
	return Description{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreDescription(s string) Description { return Description{value: s} }

func (d Description) String() string { return d.value }
