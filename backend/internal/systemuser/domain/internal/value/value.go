// Package value holds the system user value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrInvalidID = errors.New("システムユーザーの ID が正しくありません")

// IDPrefix and IDRandomLength give IDs like the Python version's ("sysuser-" and 8 letters or digits).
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

// AccountID refers to an account of the account context (the owner, or the creator of a key).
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

// Name lengths match the Python version.
const (
	NameMinLength = 1
	NameMaxLength = 64
)

// Name is 1-64 characters (not bytes). It is unique among all system users, deleted ones included
// (as in the Python version); the repository checks that.
type Name struct{ value string }

func NewName(s string) (Name, error) {
	switch n := utf8.RuneCountInString(s); {
	case n < NameMinLength:
		return Name{}, &ValidationError{Field: "username", Kind: KindTooShort, Limit: NameMinLength}
	case n > NameMaxLength:
		return Name{}, &ValidationError{Field: "username", Kind: KindTooLong, Limit: NameMaxLength}
	}
	return Name{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreName(s string) Name { return Name{value: s} }

func (n Name) String() string { return n.value }

func (n Name) IsZero() bool { return n.value == "" }

// ApplicationURL is where the system user's access tokens are used; it becomes an aud of the token.
// As in the Python version its format is not checked, but it must not be empty: an empty aud would
// match any application that checks for an empty audience.
type ApplicationURL struct{ value string }

func NewApplicationURL(s string) (ApplicationURL, error) {
	if s == "" {
		return ApplicationURL{}, &ValidationError{Field: "application_urls", Kind: KindTooShort, Limit: 1}
	}
	return ApplicationURL{value: s}, nil
}

// NewApplicationURLs validates each URL and drops repeated ones, keeping the first occurrence.
func NewApplicationURLs(ss []string) ([]ApplicationURL, error) {
	out := make([]ApplicationURL, 0, len(ss))
	seen := map[string]bool{}
	for _, s := range ss {
		u, err := NewApplicationURL(s)
		if err != nil {
			return nil, err
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, u)
		}
	}
	return out, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreApplicationURL(s string) ApplicationURL { return ApplicationURL{value: s} }

func (u ApplicationURL) String() string { return u.value }

var ErrInvalidAccessKeyID = errors.New("アクセスキーの ID が正しくありません")

// AccessKeyID is a UUID in its canonical lower-case form. IDs are issued by the repository.
type AccessKeyID struct{ value string }

func NewAccessKeyID(s string) (AccessKeyID, error) {
	if !isUUID(s) {
		return AccessKeyID{}, ErrInvalidAccessKeyID
	}
	return AccessKeyID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAccessKeyID(s string) AccessKeyID { return AccessKeyID{value: s} }

func (id AccessKeyID) String() string { return id.value }

func (id AccessKeyID) IsZero() bool { return id.value == "" }

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !('0' <= r && r <= '9' || 'a' <= r && r <= 'f') {
				return false
			}
		}
	}
	return true
}

const AccessKeyNameMaxLength = 64

// AccessKeyName is at most 64 characters. It is required, but may be empty (as in the Python version).
type AccessKeyName struct{ value string }

// NewAccessKeyName takes a pointer because a missing name and an empty one are different errors.
func NewAccessKeyName(s *string) (AccessKeyName, error) {
	if s == nil {
		return AccessKeyName{}, &ValidationError{Field: "name", Kind: KindRequired}
	}
	if utf8.RuneCountInString(*s) > AccessKeyNameMaxLength {
		return AccessKeyName{}, &ValidationError{Field: "name", Kind: KindTooLong, Limit: AccessKeyNameMaxLength}
	}
	return AccessKeyName{value: *s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAccessKeyName(s string) AccessKeyName { return AccessKeyName{value: s} }

func (n AccessKeyName) String() string { return n.value }

// Description is an optional free text about an access key. It has no rule besides being optional.
type Description struct {
	value string
	set   bool
}

func NewDescription(s *string) Description {
	if s == nil {
		return Description{}
	}
	return Description{value: *s, set: true}
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreDescription(s *string) Description { return NewDescription(s) }

// Ptr returns nil if there is no description.
func (d Description) Ptr() *string {
	if !d.set {
		return nil
	}
	v := d.value
	return &v
}

// The secret looks like the Python version's: a prefix and random letters or digits, 128 characters in all.
const (
	accessKeySecretPrefix       = "SYSUSER-ACCESS-KEY-"
	AccessKeySecretRandomLength = 128 - len(accessKeySecretPrefix)
)

var ErrInvalidAccessKeySecret = errors.New("アクセスキーの値が正しくありません")

// AccessKeySecret is the value of an access key. It is shown once, when the key is issued;
// only its hash is stored.
type AccessKeySecret struct{ value string }

// NewAccessKeySecret builds the secret from random letters or digits (AccessKeySecretRandomLength of them).
func NewAccessKeySecret(random string) (AccessKeySecret, error) {
	if len(random) != AccessKeySecretRandomLength || !alphanumeric(random) {
		return AccessKeySecret{}, ErrInvalidAccessKeySecret
	}
	return AccessKeySecret{value: accessKeySecretPrefix + random}, nil
}

func (s AccessKeySecret) Reveal() string { return s.value }

func (s AccessKeySecret) Hash() AccessKeyHash { return HashAccessKey(s.value) }

// AccessKeyHash is the SHA-256 (hex) of an access key, as stored by the Python version.
type AccessKeyHash struct{ value string }

// HashAccessKey hashes a presented key. Any string can be presented; one that is not a key
// simply matches no stored hash.
func HashAccessKey(raw string) AccessKeyHash {
	sum := sha256.Sum256([]byte(raw))
	return AccessKeyHash{value: hex.EncodeToString(sum[:])}
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAccessKeyHash(s string) AccessKeyHash { return AccessKeyHash{value: s} }

func (h AccessKeyHash) String() string { return h.value }

func alphanumeric(s string) bool {
	for _, r := range s {
		if !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9') {
			return false
		}
	}
	return true
}
