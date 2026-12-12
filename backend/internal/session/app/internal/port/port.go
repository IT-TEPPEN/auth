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
}

// AuditLog records an event in the transaction in ctx, if any (ADR-012).
type AuditLog interface {
	Record(ctx context.Context, e audit.Event) error
}

// LegacyAccessTokenCodecPort signs and verifies legacy-format access tokens (ADR-020).
// Verification errors are domain.ErrToken*.
type LegacyAccessTokenCodecPort interface {
	// Encode adds the issue and expiry times and jti.
	Encode(ctx context.Context, claims map[string]any) (string, error)
	// Decode checks aud only if audience is not nil.
	Decode(ctx context.Context, raw string, audience *domain.Audience) (map[string]any, error)
}

// LegacyRefreshTokenCodecPort signs and verifies legacy-format refresh tokens, which have no aud.
// Verification errors are domain.ErrToken*.
type LegacyRefreshTokenCodecPort interface {
	// Encode adds the issue and expiry times and jti.
	Encode(ctx context.Context, claims map[string]any) (string, error)
	// Decode is called with a nil audience.
	Decode(ctx context.Context, raw string, audience *domain.Audience) (map[string]any, error)
	// Peek reads claims without verifying them; sign-out uses it to find the session to delete.
	Peek(ctx context.Context, raw string) (map[string]any, error)
	Lifetime() time.Duration
}

// StandardAccessTokenCodecPort signs and verifies standard-format access tokens (ADR-020 §3). Only the
// implementation knows the JWT claims; use cases see domain.StandardAccessToken.
type StandardAccessTokenCodecPort interface {
	Issue(ctx context.Context, t domain.StandardAccessToken) (string, error)
	// Verify checks the signature, typ, iss, aud (it must include audience) and exp. Errors are
	// domain.ErrToken* for a bad token, others for a failure to check it (e.g. reading the key).
	Verify(ctx context.Context, raw string, audience domain.ResourceAudience) (domain.StandardAccessToken, error)
}

// SubjectReaderPort reads the token owner from the account and organization contexts.
type SubjectReaderPort interface {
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

// LegacyJWKSPort returns the public keys of legacy-format access tokens.
type LegacyJWKSPort interface {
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

// SessionListingPort lists the sessions of other applications (never this application's own).
type SessionListingPort interface {
	// ApplicationSessions lists every account's sessions if account is nil, ordered by account and audience.
	ApplicationSessions(ctx context.Context, account *domain.AccountID) ([]SessionRow, error)
}

// SystemUserDirectoryPort reads system users from the systemuser context.
type SystemUserDirectoryPort interface {
	// ByAccessKey returns the system user of a usable access key, or usecase.ErrInvalidAccessKey.
	ByAccessKey(ctx context.Context, accessKey string) (*domain.SystemSubject, error)
	// ByID returns nil if the system user does not exist.
	ByID(ctx context.Context, id domain.SystemUserID) (*domain.SystemSubject, error)
}
