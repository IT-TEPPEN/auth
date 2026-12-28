package value

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
)

var (
	ErrInvalidAuthorizationRequestID = errors.New("認可リクエストの ID が正しくありません")
	ErrInvalidAuthorizationCodeHash  = errors.New("認可コードのハッシュが正しくありません")
	ErrInvalidRedirectURI            = errors.New("redirect_uri が正しくありません")
	ErrInvalidState                  = errors.New("state が長すぎます")
	ErrInvalidNonce                  = errors.New("nonce が長すぎます")
	// ErrPKCERequired: every authorization request carries an S256 code_challenge (ADR-010 §2).
	ErrPKCERequired = errors.New("PKCE（S256 の code_challenge）を付けてください")
)

// maxStateLength and maxNonceLength bound what an app may make us keep; they are not protocol limits.
const (
	maxStateLength       = 2048
	maxNonceLength       = 512
	maxRedirectURILength = 2048
)

// AuthorizationRequestID names an authorization request kept while the user signs in. The sign-in
// screen carries it back to the server (ADR-010 §2).
type AuthorizationRequestID struct{ value string }

func NewAuthorizationRequestID(s string) (AuthorizationRequestID, error) {
	if s == "" || len(s) > 64 || !isVisibleASCII(s) {
		return AuthorizationRequestID{}, ErrInvalidAuthorizationRequestID
	}
	return AuthorizationRequestID{value: s}, nil
}

func (id AuthorizationRequestID) String() string { return id.value }

func (id AuthorizationRequestID) IsZero() bool { return id.value == "" }

// AuthorizationCodeHash is the SHA-256 hex of an authorization code, kept instead of the code.
type AuthorizationCodeHash struct{ value string }

func NewAuthorizationCodeHash(s string) (AuthorizationCodeHash, error) {
	if len(s) != 64 || strings.Trim(s, "0123456789abcdef") != "" {
		return AuthorizationCodeHash{}, ErrInvalidAuthorizationCodeHash
	}
	return AuthorizationCodeHash{value: s}, nil
}

func (h AuthorizationCodeHash) String() string { return h.value }

func (h AuthorizationCodeHash) IsZero() bool { return h.value == "" }

// RedirectURI is where the code goes: an absolute URI the app registered, compared exactly.
type RedirectURI struct{ value string }

func NewRedirectURI(s string) (RedirectURI, error) {
	if s == "" || len(s) > maxRedirectURILength || strings.Contains(s, "#") {
		return RedirectURI{}, ErrInvalidRedirectURI
	}
	if u, err := url.Parse(s); err != nil || !u.IsAbs() {
		return RedirectURI{}, ErrInvalidRedirectURI
	}
	return RedirectURI{value: s}, nil
}

func (u RedirectURI) String() string { return u.value }

// State and Nonce are the app's own values, given back as they came: state with the code, nonce in
// the ID token. Either may be empty.
type State struct{ value string }

func NewState(s string) (State, error) {
	if len(s) > maxStateLength {
		return State{}, ErrInvalidState
	}
	return State{value: s}, nil
}

func (s State) String() string { return s.value }

type Nonce struct{ value string }

func NewNonce(s string) (Nonce, error) {
	if len(s) > maxNonceLength {
		return Nonce{}, ErrInvalidNonce
	}
	return Nonce{value: s}, nil
}

func (n Nonce) String() string { return n.value }

// CodeChallenge is PKCE's S256 code_challenge (RFC 7636 §4.2): BASE64URL(SHA-256(code_verifier)),
// 43 characters. The plain method is not accepted.
type CodeChallenge struct{ value string }

const s256ChallengeLength = 43

func NewCodeChallenge(challenge, method string) (CodeChallenge, error) {
	if method != "S256" || len(challenge) != s256ChallengeLength ||
		strings.Trim(challenge, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_") != "" {
		return CodeChallenge{}, ErrPKCERequired
	}
	return CodeChallenge{value: challenge}, nil
}

func (c CodeChallenge) String() string { return c.value }

// ErrInvalidCodeVerifier: not a PKCE code_verifier (RFC 7636 §4.1).
var ErrInvalidCodeVerifier = errors.New("code_verifier が正しくありません")

// CodeVerifier is PKCE's code_verifier: 43 to 128 unreserved characters (RFC 7636 §4.1).
type CodeVerifier struct{ value string }

func NewCodeVerifier(s string) (CodeVerifier, error) {
	if len(s) < 43 || len(s) > 128 ||
		strings.Trim(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~") != "" {
		return CodeVerifier{}, ErrInvalidCodeVerifier
	}
	return CodeVerifier{value: s}, nil
}

// Verifies: BASE64URL(SHA-256(v)) is the challenge (RFC 7636 §4.6). A request without a challenge
// is traded only without a verifier, so that nobody can strip the challenge unnoticed (RFC 9700 §4.8.2).
func (c CodeChallenge) Verifies(v CodeVerifier) bool {
	if c.value == "" {
		return v.value == ""
	}
	sum := sha256.Sum256([]byte(v.value))
	return v.value != "" && base64.RawURLEncoding.EncodeToString(sum[:]) == c.value
}
