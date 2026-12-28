package value

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var (
	ErrInvalidApprovalRequestID = errors.New("承認の申し込みの ID が正しくありません")
	ErrInvalidPublicKey         = errors.New("公開鍵が正しくありません")
)

// ApprovalRequestLifetime is how long a request for the approval waits for an administrator (ADR-026 §8).
const ApprovalRequestLifetime = 7 * 24 * time.Hour

// AppKeyPath is where an app publishes the key it wants to be approved with, under its URL, as a JWK
// Set with that key alone (RFC 7517 §5).
const AppKeyPath = "/auth-setup/jwks.json"

// ApprovalRequestIDPrefix and ApprovalRequestIDRandomLength give IDs of "apr-" and 8 letters or digits.
const (
	ApprovalRequestIDPrefix       = "apr-"
	ApprovalRequestIDRandomLength = 8
	approvalRequestIDMaxLength    = 64
)

// ApprovalRequestID names one request, so that an administrator decides on the one they read, not
// on one that took its place.
type ApprovalRequestID struct{ value string }

func NewApprovalRequestID(s string) (ApprovalRequestID, error) {
	rest, ok := strings.CutPrefix(s, ApprovalRequestIDPrefix)
	if !ok || rest == "" || len(s) > approvalRequestIDMaxLength || !alphanumeric(rest) {
		return ApprovalRequestID{}, ErrInvalidApprovalRequestID
	}
	return ApprovalRequestID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreApprovalRequestID(s string) ApprovalRequestID { return ApprovalRequestID{value: s} }

func (id ApprovalRequestID) String() string { return id.value }

func (id ApprovalRequestID) IsZero() bool { return id.value == "" }

// PublicKey is an app's key: a JWK with its public members only (RFC 7517), and its thumbprint
// (RFC 7638), which people compare. The infra reads and checks it.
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
		return RepositoryURL{}, &validation.Violation{Kind: validation.KindTooLong, Max: RepositoryURLMaxLength}
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || u.User != nil {
		return RepositoryURL{}, &validation.Violation{Kind: validation.KindInvalidFormat}
	}
	return RepositoryURL{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreRepositoryURL(s string) RepositoryURL { return RepositoryURL{value: s} }

func (u RepositoryURL) String() string { return u.value }

func (u RepositoryURL) IsZero() bool { return u.value == "" }

// ValidateApprovalRequest returns a *validation.Error with every violation.
func ValidateApprovalRequest(repositoryURL string) (RepositoryURL, error) {
	var v validation.Violations
	out, err := NewRepositoryURL(repositoryURL)
	v.Add("repository_url", err)
	return out, v.Err()
}

// ApprovalRequestValues are what an owner requests the approval with (ADR-026 §8). URL is where the
// key was taken from, zero if the owner pasted it.
type ApprovalRequestValues struct {
	ID         ApprovalRequestID
	Key        PublicKey
	URL        AppURL
	Repository RepositoryURL
}

// KeyStatus is what the auth app answers an app that asks about its key.
type KeyStatus struct{ value string }

var (
	KeyApproved  = KeyStatus{"approved"}
	KeyRequested = KeyStatus{"requested"}
	KeyRejected  = KeyStatus{"rejected"}
	KeyExpired   = KeyStatus{"expired"} // no administrator decided in time
	KeyUnknown   = KeyStatus{"unknown"}
)

func (s KeyStatus) String() string { return s.value }
