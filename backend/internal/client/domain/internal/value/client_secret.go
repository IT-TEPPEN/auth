package value

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidClientSecretID = errors.New("client_secret の ID が正しくありません")

// ClientSecretIDPrefix and ClientSecretIDRandomLength give IDs of "cs-" and 8 letters or digits.
const (
	ClientSecretIDPrefix       = "cs-"
	ClientSecretIDRandomLength = 8
	clientSecretIDMaxLength    = 64
)

// ClientSecretID names a client_secret in the API and the audit log; the value itself is never shown again.
type ClientSecretID struct{ value string }

func NewClientSecretID(s string) (ClientSecretID, error) {
	rest, ok := strings.CutPrefix(s, ClientSecretIDPrefix)
	if !ok || rest == "" || len(s) > clientSecretIDMaxLength || !alphanumeric(rest) {
		return ClientSecretID{}, ErrInvalidClientSecretID
	}
	return ClientSecretID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreClientSecretID(s string) ClientSecretID { return ClientSecretID{value: s} }

func (id ClientSecretID) String() string { return id.value }

func (id ClientSecretID) IsZero() bool { return id.value == "" }

const ClientSecretNameMaxLength = 64

// ClientSecretName tells the owners which app server holds the client_secret.
type ClientSecretName struct{ value string }

func NewClientSecretName(s string) (ClientSecretName, error) {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return ClientSecretName{}, &Violation{Kind: KindTooShort, Min: 1}
	case n > ClientSecretNameMaxLength:
		return ClientSecretName{}, &Violation{Kind: KindTooLong, Max: ClientSecretNameMaxLength}
	}
	return ClientSecretName{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreClientSecretName(s string) ClientSecretName { return ClientSecretName{value: s} }

func (n ClientSecretName) String() string { return n.value }

// A client_secret is ClientSecretPrefix and ClientSecretRandomLength letters or digits. The prefix
// lets a client_secret left in a log or a repository be recognized.
const (
	ClientSecretPrefix       = "auth_cs_"
	ClientSecretRandomLength = 40
)

// ClientSecretHash is the SHA-256 hex kept instead of the client_secret.
type ClientSecretHash struct{ value string }

func NewClientSecretHash(s string) (ClientSecretHash, error) {
	if len(s) != 64 || strings.Trim(s, "0123456789abcdef") != "" {
		return ClientSecretHash{}, errors.New("client_secret のハッシュが正しくありません")
	}
	return ClientSecretHash{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreClientSecretHash(s string) ClientSecretHash { return ClientSecretHash{value: s} }

func (h ClientSecretHash) String() string { return h.value }

// MaxClientSecretLifetimeDays: every client_secret expires, within two years, so that one leaked
// unnoticed stops working.
const MaxClientSecretLifetimeDays = 730

// ClientSecretLifetime is how long a client_secret works after it is issued.
type ClientSecretLifetime struct{ days int64 }

func NewClientSecretLifetime(days int64) (ClientSecretLifetime, error) {
	switch {
	case days < 1:
		return ClientSecretLifetime{}, &Violation{Kind: KindTooShort, Min: 1}
	case days > MaxClientSecretLifetimeDays:
		return ClientSecretLifetime{}, &Violation{Kind: KindTooLong, Max: MaxClientSecretLifetimeDays}
	}
	return ClientSecretLifetime{days: days}, nil
}

func (l ClientSecretLifetime) ExpiresAt(issuedAt time.Time) time.Time {
	return issuedAt.Add(time.Duration(l.days) * 24 * time.Hour)
}

// ClientSecretInput is a client_secret as an owner asks for it.
type ClientSecretInput struct {
	Name          string
	ExpiresInDays int64
}

// ClientSecretValues are the checked values of a ClientSecretInput.
type ClientSecretValues struct {
	Name     ClientSecretName
	Lifetime ClientSecretLifetime
}

// ValidateClientSecret checks every field and returns all violations at once, named after the
// request's fields.
func ValidateClientSecret(in ClientSecretInput) (ClientSecretValues, error) {
	var v Violations
	var out ClientSecretValues
	var err error
	out.Name, err = NewClientSecretName(in.Name)
	v.Add("name", err)
	out.Lifetime, err = NewClientSecretLifetime(in.ExpiresInDays)
	v.Add("expires_in_days", err)
	if err := v.Err(); err != nil {
		return ClientSecretValues{}, err
	}
	return out, nil
}
