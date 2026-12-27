package value

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrInvalidUserCode   = errors.New("確認コードが正しくありません")
	ErrInvalidDeviceCode = errors.New("device_code が正しくありません")
	ErrInvalidPublicKey  = errors.New("公開鍵が正しくありません")
)

// RegistrationLifetime is how long an app's registration waits for an owner to request the approval,
// and ApprovalRequestLifetime how long that request waits for an administrator (ADR-026 §8).
// RegistrationInterval is how often the app may ask for the answer (RFC 8628 §3.5).
const (
	RegistrationLifetime    = 10 * time.Minute
	ApprovalRequestLifetime = 7 * 24 * time.Hour
	RegistrationInterval    = 5 * time.Second
)

// UserCodeLetters are the letters of a user code: consonants only, so that a code spells no word
// and reads aloud without mistakes (RFC 8628 §6.1).
const UserCodeLetters = "BCDFGHJKLMNPQRSTVWXZ"

const userCodeLength = 8

// UserCode is the code by which people open an app's registration (ADR-026 §8), as "BCDF-GHJK".
type UserCode struct{ value string }

// NewUserCode accepts the code as people type it: in either case, with or without the hyphen and spaces.
func NewUserCode(s string) (UserCode, error) {
	letters := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(s))
	if len(letters) != userCodeLength {
		return UserCode{}, ErrInvalidUserCode
	}
	for _, r := range letters {
		if !strings.ContainsRune(UserCodeLetters, r) {
			return UserCode{}, ErrInvalidUserCode
		}
	}
	return UserCode{value: letters[:4] + "-" + letters[4:]}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreUserCode(s string) UserCode { return UserCode{value: s} }

func (c UserCode) String() string { return c.value }

func (c UserCode) IsZero() bool { return c.value == "" }

// DeviceCodeHash is what is stored of the device_code an app asks for the answer with; the code
// itself goes only to the app.
type DeviceCodeHash struct{ value string }

func NewDeviceCodeHash(s string) (DeviceCodeHash, error) {
	if s == "" {
		return DeviceCodeHash{}, ErrInvalidDeviceCode
	}
	return DeviceCodeHash{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreDeviceCodeHash(s string) DeviceCodeHash { return DeviceCodeHash{value: s} }

func (h DeviceCodeHash) String() string { return h.value }

// PublicKey is an app's key: a JWK with its public members only (RFC 7517), and its thumbprint
// (RFC 7638), which people compare. The infra reads it from a signed request and checks it.
type PublicKey struct{ jwk, thumbprint string }

func NewPublicKey(jwk, thumbprint string) (PublicKey, error) {
	if jwk == "" || thumbprint == "" {
		return PublicKey{}, ErrInvalidPublicKey
	}
	return PublicKey{jwk: jwk, thumbprint: thumbprint}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestorePublicKey(jwk, thumbprint string) PublicKey {
	return PublicKey{jwk: jwk, thumbprint: thumbprint}
}

func (k PublicKey) JWK() string { return k.jwk }

func (k PublicKey) Thumbprint() string { return k.thumbprint }

func (k PublicKey) IsZero() bool { return k.jwk == "" }

const RepositoryURLMaxLength = 500

// RepositoryURL is where an administrator reads the app's source code before approving it (ADR-026
// §8). User info is refused: it could be a password, and the URL is shown and recorded.
type RepositoryURL struct{ value string }

func NewRepositoryURL(s string) (RepositoryURL, error) {
	if utf8.RuneCountInString(s) > RepositoryURLMaxLength {
		return RepositoryURL{}, &Violation{Kind: KindTooLong, Max: RepositoryURLMaxLength}
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || u.User != nil {
		return RepositoryURL{}, &Violation{Kind: KindInvalidFormat}
	}
	return RepositoryURL{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreRepositoryURL(s string) RepositoryURL { return RepositoryURL{value: s} }

func (u RepositoryURL) String() string { return u.value }

func (u RepositoryURL) IsZero() bool { return u.value == "" }

// ValidateApprovalRequest returns a *ValidationError with every violation.
func ValidateApprovalRequest(repositoryURL string) (RepositoryURL, error) {
	var v Violations
	out, err := NewRepositoryURL(repositoryURL)
	v.Add("repository_url", err)
	return out, v.Err()
}

// RegistrationStatus is where an app's registration stands.
type RegistrationStatus struct{ value string }

var (
	// RegistrationStarted: the app sent its key; no owner has requested the approval with it.
	RegistrationStarted   = RegistrationStatus{"started"}
	RegistrationRequested = RegistrationStatus{"requested"}
	RegistrationApproved  = RegistrationStatus{"approved"}
	RegistrationRejected  = RegistrationStatus{"rejected"}
)

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreRegistrationStatus(s string) RegistrationStatus { return RegistrationStatus{value: s} }

func (s RegistrationStatus) String() string { return s.value }

// RegistrationRequest is what an app starts a registration with: the codes made for it, the key the
// request was signed with, and where it came from.
type RegistrationRequest struct {
	UserCode   UserCode
	DeviceCode DeviceCodeHash
	Key        PublicKey
	From       string // the IP address the request came from, for people to see
}
