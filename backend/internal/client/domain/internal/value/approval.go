package value

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidUserCode   = errors.New("確認コードが正しくありません")
	ErrInvalidDeviceCode = errors.New("device_code が正しくありません")
	ErrInvalidPublicKey  = errors.New("公開鍵が正しくありません")
)

// RegistrationLifetime is how long a request for the app approval waits for an administrator
// (ADR-026 §8); RegistrationInterval is how often the app may ask for the answer (RFC 8628 §3.5).
const (
	RegistrationLifetime = 10 * time.Minute
	RegistrationInterval = 5 * time.Second
)

// UserCodeLetters are the letters of a user code: consonants only, so that a code spells no word
// and reads aloud without mistakes (RFC 8628 §6.1).
const UserCodeLetters = "BCDFGHJKLMNPQRSTVWXZ"

const userCodeLength = 8

// UserCode is the code an administrator enters to approve an app (ADR-026 §8), as "BCDF-GHJK".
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

// RegistrationStatus is where a request for the app approval stands.
type RegistrationStatus struct{ value string }

var (
	RegistrationRequested = RegistrationStatus{"requested"}
	RegistrationApproved  = RegistrationStatus{"approved"}
	RegistrationRejected  = RegistrationStatus{"rejected"}
)

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreRegistrationStatus(s string) RegistrationStatus { return RegistrationStatus{value: s} }

func (s RegistrationStatus) String() string { return s.value }

// RegistrationRequest is an app's checked request for the approval: the codes the repository and the
// use case made, the key the request was signed with, and where it came from.
type RegistrationRequest struct {
	UserCode   UserCode
	DeviceCode DeviceCodeHash
	Key        PublicKey
	From       string // the IP address the request came from, for the administrator to see
}
