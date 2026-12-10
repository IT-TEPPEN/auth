package value

import (
	"crypto/rsa"
	"errors"
	"math/big"
	"time"
)

var (
	ErrInvalidKeyPurpose = errors.New("署名の鍵の用途が正しくありません")
	ErrInvalidKeyID      = errors.New("署名の鍵の ID（kid）が正しくありません")
	ErrInvalidPublicKey  = errors.New("署名の鍵の公開鍵が正しくありません")
)

// The schedule of a standard-format signing key (ADR-021 §3).
const (
	// KeyPublishLead is how long a key is in the JWKS before it signs, so that receivers that
	// cache the JWKS (max-age 1 hour) know it by then.
	KeyPublishLead = 24 * time.Hour
	// KeySigningPeriod is how long a key signs.
	KeySigningPeriod = 30 * 24 * time.Hour
	// ClockSkew is added to how long a key still verifies after it stops signing, for servers
	// whose clocks differ a little.
	ClockSkew = 5 * time.Minute
)

// KeyPurpose is what a standard-format key signs. Each purpose has its own keys (ADR-020 §1).
type KeyPurpose struct{ value string }

// StandardAccessTokenKeys sign standard-format access tokens.
var StandardAccessTokenKeys = KeyPurpose{value: "standard_access_token"}

func ParseKeyPurpose(s string) (KeyPurpose, error) {
	if s == StandardAccessTokenKeys.value {
		return StandardAccessTokenKeys, nil
	}
	return KeyPurpose{}, ErrInvalidKeyPurpose
}

func (p KeyPurpose) String() string { return p.value }

func (p KeyPurpose) IsZero() bool { return p.value == "" }

// VerifyWindow is how long a key still verifies after it stops signing: the longest lifetime of
// the tokens it signs, plus ClockSkew.
func (p KeyPurpose) VerifyWindow() time.Duration {
	return MaxAccessTokenLifetime + ClockSkew
}

// KeyID is the kid of a standard-format key.
type KeyID struct{ value string }

func NewKeyID(s string) (KeyID, error) {
	if s == "" || len(s) > 255 || !isVisibleASCII(s) {
		return KeyID{}, ErrInvalidKeyID
	}
	return KeyID{value: s}, nil
}

func (id KeyID) String() string { return id.value }

func (id KeyID) IsZero() bool { return id.value == "" }

// minRSABits follows NIST SP 800-57 (2048 bits until 2030).
const minRSABits = 2048

// SigningPublicKey is the public half of a signing key and the JWS algorithm it is for.
type SigningPublicKey struct {
	algorithm string
	rsa       *rsa.PublicKey
}

// NewRS256PublicKey copies key, so that the value cannot change afterwards.
func NewRS256PublicKey(key *rsa.PublicKey) (SigningPublicKey, error) {
	if key == nil || key.N == nil || key.N.BitLen() < minRSABits || key.E < 3 || key.E%2 == 0 {
		return SigningPublicKey{}, ErrInvalidPublicKey
	}
	return SigningPublicKey{algorithm: "RS256", rsa: &rsa.PublicKey{N: new(big.Int).Set(key.N), E: key.E}}, nil
}

// Algorithm is the JWS alg, e.g. "RS256".
func (k SigningPublicKey) Algorithm() string { return k.algorithm }

// RSA returns a copy.
func (k SigningPublicKey) RSA() *rsa.PublicKey {
	return &rsa.PublicKey{N: new(big.Int).Set(k.rsa.N), E: k.rsa.E}
}

func (k SigningPublicKey) IsZero() bool { return k.rsa == nil }

// KeyState is where a key is in its schedule (ADR-021 §3). It is never stored: it follows from
// the schedule and the time.
type KeyState struct{ name string }

var (
	KeyNext       = KeyState{name: "next"}
	KeySigning    = KeyState{name: "signing"}
	KeyVerifyOnly = KeyState{name: "verify_only"}
	KeyRetired    = KeyState{name: "retired"}
	KeyRevoked    = KeyState{name: "revoked"}
)

func (s KeyState) String() string { return s.name }
