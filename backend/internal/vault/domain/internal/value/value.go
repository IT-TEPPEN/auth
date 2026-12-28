// Package value holds the vault context's value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var (
	ErrInvalidItemID    = errors.New("秘密の項目の ID が正しくありません")
	ErrInvalidGroupID   = errors.New("グループの ID が正しくありません")
	ErrInvalidAccountID = errors.New("アカウントの ID が正しくありません")
)

// ItemIDPrefix and ItemIDRandomLength give IDs of "secret-" and 8 letters or digits.
const (
	ItemIDPrefix       = "secret-"
	ItemIDRandomLength = 8
	idMaxLength        = 64
)

// ItemID is "secret-" followed by letters or digits. IDs are issued by the repository.
type ItemID struct{ value string }

func NewItemID(s string) (ItemID, error) {
	rest, ok := strings.CutPrefix(s, ItemIDPrefix)
	if !ok || rest == "" || len(s) > idMaxLength || !alphanumeric(rest) {
		return ItemID{}, ErrInvalidItemID
	}
	return ItemID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreItemID(s string) ItemID { return ItemID{value: s} }

func (id ItemID) String() string { return id.value }

func (id ItemID) IsZero() bool { return id.value == "" }

// GroupID refers to a group of the group context (ADR-022), which owns the item. Its form is the
// group context's: here it is only an opaque, bounded string.
type GroupID struct{ value string }

func NewGroupID(s string) (GroupID, error) {
	if s == "" || len(s) > idMaxLength {
		return GroupID{}, ErrInvalidGroupID
	}
	return GroupID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGroupID(s string) GroupID { return GroupID{value: s} }

func (id GroupID) String() string { return id.value }

func (id GroupID) IsZero() bool { return id.value == "" }

// AccountID refers to an account of the account context: the person who changes an item.
type AccountID struct{ value int64 }

func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

func (id AccountID) Int64() int64 { return id.value }

func (id AccountID) IsZero() bool { return id.value <= 0 }

func alphanumeric(s string) bool {
	for _, r := range s {
		if !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9') {
			return false
		}
	}
	return true
}

const ItemNameMaxLength = 100

// ItemName is what people see; it is unique in its group.
type ItemName struct{ value string }

func NewItemName(s string) (ItemName, error) {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return ItemName{}, &validation.Violation{Kind: validation.KindTooShort, Min: 1}
	case n > ItemNameMaxLength:
		return ItemName{}, &validation.Violation{Kind: validation.KindTooLong, Max: ItemNameMaxLength}
	}
	return ItemName{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreItemName(s string) ItemName { return ItemName{value: s} }

func (n ItemName) String() string { return n.value }

const (
	TagMaxLength = 50
	MaxTags      = 10
)

// Tag sorts items for people; it is not used to decide who may use them.
type Tag struct{ value string }

func NewTag(s string) (Tag, error) {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return Tag{}, &validation.Violation{Kind: validation.KindTooShort, Min: 1}
	case n > TagMaxLength:
		return Tag{}, &validation.Violation{Kind: validation.KindTooLong, Max: TagMaxLength}
	}
	return Tag{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreTag(s string) Tag { return Tag{value: s} }

func (t Tag) String() string { return t.value }

// Tags are the names of tags, in order.
func Tags(tags []Tag) []string {
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.value
	}
	return names
}

var ErrUnknownUsage = errors.New("知らない使い方です")

// Usage is how an item is used (ADR-016 §5). Mediated and System keep the value away from people.
type Usage struct{ value string }

var (
	// UsageMediated (①): an application uses the secret for a person, who never sees the value.
	UsageMediated = Usage{value: "mediated"}
	// UsageSystem (②): the systems allowed take it out.
	UsageSystem = Usage{value: "system"}
	// UsageShown (③): the members of the group may see and download the value.
	UsageShown = Usage{value: "shown"}
)

// ParseUsage reads a stored or requested usage; it refuses an unknown one.
func ParseUsage(s string) (Usage, error) {
	for _, u := range []Usage{UsageMediated, UsageSystem, UsageShown} {
		if u.value == s {
			return u, nil
		}
	}
	return Usage{}, ErrUnknownUsage
}

func (u Usage) String() string { return u.value }

var ErrUnknownStatus = errors.New("知らない状態です")

// Status: a suspended item refuses every use, and is kept so that it can be made active again
// (ADR-016 §2).
type Status struct{ value string }

var (
	StatusActive    = Status{value: "active"}
	StatusSuspended = Status{value: "suspended"}
)

// ParseStatus reads a stored status; it refuses an unknown one.
func ParseStatus(s string) (Status, error) {
	for _, st := range []Status{StatusActive, StatusSuspended} {
		if st.value == s {
			return st, nil
		}
	}
	return Status{}, ErrUnknownStatus
}

func (s Status) String() string { return s.value }
