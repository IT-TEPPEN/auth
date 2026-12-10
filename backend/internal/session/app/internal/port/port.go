// Package port defines the ports of the session use cases (implemented in session/infra and cmd/server).
package port

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Locker takes a named exclusive lock for the rest of the transaction.
type Locker interface {
	Lock(ctx context.Context, name string) error
}

// SigningKeyPairs makes and keeps the private halves of standard-format keys (ADR-021 §2); use
// cases see only kids and public halves.
type SigningKeyPairs interface {
	// Generate makes a key pair and stores its private half sealed. Call it in the transaction that
	// saves the key with SaveKeyRing: the stored private half needs the key at commit.
	Generate(ctx context.Context, purpose domain.KeyPurpose) (domain.KeyID, domain.SigningPublicKey, error)
	// Discard deletes the private halves of keys that no longer sign; ids without one are skipped.
	Discard(ctx context.Context, ids []domain.KeyID) error
	// Signer opens the private half of a key that signs or will (domain.SigningKey.NeedsPrivateKey).
	Signer(ctx context.Context, id domain.KeyID, purpose domain.KeyPurpose) (Signer, error)
}

// Signer signs with one key. The private half stays in infra (in memory once opened, or in KMS),
// so the use case passes the signer to the token codec instead of getting the key.
type Signer interface {
	KeyID() domain.KeyID
	// Algorithm is the JWS alg, e.g. "RS256".
	Algorithm() string
	// Sign returns the JWS signature of signingInput (RFC 7515 §5.1), not yet base64url-encoded.
	Sign(ctx context.Context, signingInput []byte) ([]byte, error)
}

// AuditLog records an event in the transaction in ctx, if any (ADR-012).
type AuditLog interface {
	Record(ctx context.Context, e audit.Event) error
}

// TokenCodec signs and verifies one kind of token. Verification errors are domain.ErrToken*.
type TokenCodec interface {
	// Encode adds the issue and expiry times and jti.
	Encode(ctx context.Context, claims map[string]any) (string, error)
	// Decode checks aud only if audience is not nil. Refresh tokens have no aud.
	Decode(ctx context.Context, raw string, audience *domain.Audience) (map[string]any, error)
	// Peek reads claims without verifying them; sign-out uses it to find the session to delete.
	Peek(ctx context.Context, raw string) (map[string]any, error)
	Lifetime() time.Duration
}

// StandardAccessTokens encodes and checks standard-format access tokens (ADR-020 §3) with the keys
// it is given; which key to use is decided by the use case from the key ring. Only the
// implementation knows the JWT claims; use cases see domain.StandardAccessToken.
type StandardAccessTokens interface {
	Issue(ctx context.Context, t domain.StandardAccessToken, signer Signer) (string, error)
	// KeyID reads the kid of raw without verifying anything, to pick the key for Verify. Errors are
	// domain.ErrTokenMissing or domain.ErrTokenInvalid.
	KeyID(ctx context.Context, raw string) (domain.KeyID, error)
	// Verify checks the signature with key, typ, iss, aud (it must include audience) and exp.
	// Errors are domain.ErrToken*.
	Verify(ctx context.Context, raw string, audience domain.ResourceAudience, key domain.SigningPublicKey) (domain.StandardAccessToken, error)
}

// SubjectReader reads the token owner from the account and organization contexts.
type SubjectReader interface {
	// Subject returns nil if the account does not exist.
	Subject(ctx context.Context, id domain.AccountID) (*domain.Subject, error)
}

// JWK is a public key in JWKS format.
type JWK struct {
	Use string `json:"use"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
}

type KeySet interface {
	JWKS(ctx context.Context) ([]JWK, error)
}

// SessionRow is a refresh session as listed to users (a read model).
type SessionRow struct {
	ID        int64 // row ID
	AccountID domain.AccountID
	Key       string
	Audience  string
	ExpiresAt time.Time
	UpdatedAt time.Time
}

// SessionListing lists the sessions of other applications (never this application's own).
type SessionListing interface {
	// ApplicationSessions lists every account's sessions if account is nil, ordered by account and audience.
	ApplicationSessions(ctx context.Context, account *domain.AccountID) ([]SessionRow, error)
}

// SystemUserDirectory reads system users from the systemuser context.
type SystemUserDirectory interface {
	// ByAccessKey returns the system user of a usable access key, or usecase.ErrInvalidAccessKey.
	ByAccessKey(ctx context.Context, accessKey string) (*domain.SystemSubject, error)
	// ByID returns nil if the system user does not exist.
	ByID(ctx context.Context, id domain.SystemUserID) (*domain.SystemSubject, error)
}
