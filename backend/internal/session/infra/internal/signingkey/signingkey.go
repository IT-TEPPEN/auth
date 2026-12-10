// Package signingkey stores the standard-format signing keys (ADR-021): the public halves and
// schedules for the domain, and the private halves sealed with envelope encryption, which never
// leave infra.
package signingkey

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type Keys struct{ db *database.DB }

var _ domain.SigningKeyRepository = (*Keys)(nil)

func NewKeys(db *database.DB) *Keys { return &Keys{db: db} }

func (r *Keys) LoadKeyRing(ctx context.Context, purpose domain.KeyPurpose) (_ domain.KeyRing, err error) {
	defer derrors.Wrap(&err, "session.Keys.LoadKeyRing")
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

// SaveKeyRing never changes a stored key's kid, purpose or public key.
func (r *Keys) SaveKeyRing(ctx context.Context, ring domain.KeyRing) (err error) {
	defer derrors.Wrap(&err, "session.Keys.SaveKeyRing")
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

type Pairs struct {
	db       *database.DB
	envelope *kms.Envelope
}

var _ app.SigningKeyPairs = (*Pairs)(nil)

func NewPairs(db *database.DB, envelope *kms.Envelope) *Pairs {
	return &Pairs{db: db, envelope: envelope}
}

func (p *Pairs) Generate(ctx context.Context, purpose domain.KeyPurpose) (_ domain.KeyID, _ domain.SigningPublicKey, err error) {
	defer derrors.Wrap(&err, "session.Pairs.Generate")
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
	sealed, err := p.envelope.Seal(ctx, der, sealingContext(id, purpose))
	if err != nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, err
	}
	if _, err := p.db.Q(ctx).Exec(ctx,
		`INSERT INTO standard_signing_private_keys (kid, ciphertext, encrypted_key) VALUES ($1, $2, $3)`,
		id.String(), sealed.Ciphertext, sealed.EncryptedKey); err != nil {
		return domain.KeyID{}, domain.SigningPublicKey{}, err
	}
	return id, public, nil
}

func (p *Pairs) Discard(ctx context.Context, ids []domain.KeyID) (err error) {
	defer derrors.Wrap(&err, "session.Pairs.Discard")
	if len(ids) == 0 {
		return nil
	}
	kids := make([]string, len(ids))
	for i, id := range ids {
		kids[i] = id.String()
	}
	_, err = p.db.Q(ctx).Exec(ctx, `DELETE FROM standard_signing_private_keys WHERE kid = ANY($1)`, kids)
	return err
}

// sealingContext binds a sealed private key to its row: copied to another kid, it does not open.
func sealingContext(id domain.KeyID, purpose domain.KeyPurpose) map[string]string {
	return map[string]string{"kid": id.String(), "purpose": purpose.String()}
}
