// Package standardtoken signs and verifies the standard-format tokens (ADR-020 §3) and keeps their
// signing keys (ADR-021), which are never the legacy keys. The private halves are stored sealed with
// envelope encryption and never leave infra.
package standardtoken

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type PostgresSigningKeyRepository struct {
	db *database.DB
	// envelope seals and opens the private halves; nil where no key is made or signs.
	envelope *kms.Envelope
	auditLog AuditLogWriter
}

type AuditLogWriter interface {
	Record(ctx context.Context, event audit.Event) error
}

var _ domain.SigningKeyRepository = (*PostgresSigningKeyRepository)(nil)

func NewPostgresSigningKeyRepository(db *database.DB, envelope *kms.Envelope, auditLog AuditLogWriter) *PostgresSigningKeyRepository {
	return &PostgresSigningKeyRepository{db: db, envelope: envelope, auditLog: auditLog}
}

var errNoEnvelope = errors.New("署名の鍵を作る設定（KMS）がありません")

func (r *PostgresSigningKeyRepository) LoadKeyRing(ctx context.Context, purpose domain.KeyPurpose) (_ domain.KeyRing, err error) {
	defer derrors.Wrap(&err, "session.PostgresSigningKeyRepository.LoadKeyRing")
	rows, err := r.db.Q(ctx).Query(ctx,
		`SELECT kid, alg, public_key, published_at, signing_from, signing_until, revoked_at
		   FROM standard_signing_keys WHERE purpose = $1`, purpose.String())
	if err != nil {
		return domain.KeyRing{}, err
	}
	keys, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.SigningKey, error) {
		var (
			kid, alg                               string
			der                                    []byte
			publishedAt, signingFrom, signingUntil time.Time
			revokedAt                              *time.Time
		)
		if err := row.Scan(&kid, &alg, &der, &publishedAt, &signingFrom, &signingUntil, &revokedAt); err != nil {
			return domain.SigningKey{}, err
		}
		id, err := domain.NewKeyID(kid)
		if err != nil {
			return domain.SigningKey{}, err
		}
		public, err := parsePublicKey(alg, der)
		if err != nil {
			return domain.SigningKey{}, err
		}
		var revoked time.Time
		if revokedAt != nil {
			revoked = *revokedAt
		}
		return domain.RestoreSigningKey(id, purpose, public, publishedAt, signingFrom, signingUntil, revoked)
	})
	if err != nil {
		return domain.KeyRing{}, err
	}
	return domain.RestoreKeyRing(purpose, keys)
}

func (r *PostgresSigningKeyRepository) Update(ctx context.Context, purpose domain.KeyPurpose, now time.Time,
	change func(context.Context, *domain.KeyRing, domain.NewKeyPair) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresSigningKeyRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if err := r.db.Lock(ctx, "signing-keys:"+purpose.String()); err != nil {
			return err
		}
		ring, err := r.LoadKeyRing(ctx, purpose)
		if err != nil {
			return err
		}
		newKeyPair := func() (domain.KeyID, domain.SigningPublicKey, error) { return r.generate(ctx, purpose) }
		if err := change(ctx, &ring, newKeyPair); err != nil {
			return err
		}
		if err := r.save(ctx, ring); err != nil {
			return err
		}
		for _, event := range ring.Events() {
			auditEvent, err := app.AuditEventOf(event)
			if err != nil {
				return err
			}
			if err := r.auditLog.Record(ctx, auditEvent); err != nil {
				return err
			}
		}
		var unneeded []string
		for _, k := range ring.Keys() {
			if !k.NeedsPrivateKey(now) {
				unneeded = append(unneeded, k.ID().String())
			}
		}
		_, err = r.db.Q(ctx).Exec(ctx, `DELETE FROM standard_signing_private_keys WHERE kid = ANY($1)`, unneeded)
		return err
	})
}

// save never changes a stored key's kid, purpose or public key.
func (r *PostgresSigningKeyRepository) save(ctx context.Context, ring domain.KeyRing) error {
	for _, k := range ring.Keys() {
		der, err := x509.MarshalPKIXPublicKey(k.PublicKey().RSA())
		if err != nil {
			return err
		}
		var revokedAt *time.Time
		if t, ok := k.RevokedAt(); ok {
			revokedAt = &t
		}
		if _, err := r.db.Q(ctx).Exec(ctx,
			`INSERT INTO standard_signing_keys
			   (kid, purpose, alg, public_key, published_at, signing_from, signing_until, revoked_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 ON CONFLICT (kid) DO UPDATE SET signing_from = EXCLUDED.signing_from,
			   signing_until = EXCLUDED.signing_until, revoked_at = EXCLUDED.revoked_at`,
			k.ID().String(), ring.ID().String(), k.PublicKey().Algorithm(), der,
			k.PublishedAt(), k.SigningFrom(), k.SigningUntil(), revokedAt); err != nil {
			return err
		}
	}
	return nil
}

var errUnknownAlgorithm = errors.New("知らない署名の方式です")

func parsePublicKey(alg string, der []byte) (domain.SigningPublicKey, error) {
	if alg != "RS256" {
		return domain.SigningPublicKey{}, errUnknownAlgorithm
	}
	key, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return domain.SigningPublicKey{}, err
	}
	rsaKey, ok := key.(*rsa.PublicKey)
	if !ok {
		return domain.SigningPublicKey{}, domain.ErrInvalidPublicKey
	}
	return domain.NewRS256PublicKey(rsaKey)
}

// rsaBits: 2048 is enough until 2030 (NIST SP 800-57) and what the legacy keys use.
const rsaBits = 2048

// generate makes a key pair and stores its private half sealed. The stored private half needs its
// key at commit.
func (r *PostgresSigningKeyRepository) generate(ctx context.Context, purpose domain.KeyPurpose) (_ domain.KeyID, _ domain.SigningPublicKey, err error) {
	defer derrors.Wrap(&err, "session.PostgresSigningKeyRepository.generate")
	if r.envelope == nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, errNoEnvelope
	}
	private, err := rsa.GenerateKey(rand.Reader, rsaBits)
	if err != nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, err
	}
	id, err := domain.NewKeyID(uuid.NewString())
	if err != nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, err
	}
	public, err := domain.NewRS256PublicKey(&private.PublicKey)
	if err != nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, err
	}
	defer clear(der)
	sealed, err := r.envelope.Seal(ctx, der, sealingContext(id, purpose))
	if err != nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, err
	}
	if _, err := r.db.Q(ctx).Exec(ctx,
		`INSERT INTO standard_signing_private_keys (kid, ciphertext, encrypted_key) VALUES ($1, $2, $3)`,
		id.String(), sealed.Ciphertext, sealed.EncryptedKey); err != nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, err
	}
	return id, public, nil
}

var errKeyPairMismatch = errors.New("秘密鍵が公開鍵と合いません")

func (r *PostgresSigningKeyRepository) openPrivateKey(ctx context.Context, key domain.SigningKey) (_ *rsa.PrivateKey, err error) {
	defer derrors.Wrap(&err, "session.PostgresSigningKeyRepository.openPrivateKey")
	if r.envelope == nil {
		return nil, errNoEnvelope
	}
	var sealed kms.Sealed
	if err := r.db.Q(ctx).QueryRow(ctx,
		`SELECT ciphertext, encrypted_key FROM standard_signing_private_keys WHERE kid = $1`, key.ID().String()).
		Scan(&sealed.Ciphertext, &sealed.EncryptedKey); err != nil {
		return nil, err
	}
	der, err := r.envelope.Open(ctx, sealed, sealingContext(key.ID(), key.Purpose()))
	if err != nil {
		return nil, err
	}
	defer clear(der)
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	private, ok := parsed.(*rsa.PrivateKey)
	if !ok || !private.PublicKey.Equal(key.PublicKey().RSA()) {
		return nil, errKeyPairMismatch
	}
	return private, nil
}

// sealingContext binds a sealed private key to its row: copied to another kid, it does not open.
func sealingContext(id domain.KeyID, purpose domain.KeyPurpose) map[string]string {
	return map[string]string{"kid": id.String(), "purpose": purpose.String()}
}
