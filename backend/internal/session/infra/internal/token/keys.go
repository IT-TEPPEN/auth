// Package token manages RS256 signing keys and signs and verifies JWTs.
//
// As in the Python version, private keys live only in memory and public keys are stored in signing_keys.
// Tokens are verified with the stored public keys, so they stay valid across servers and restarts.
package token

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"math/big"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app"
)

type Purpose string

const (
	AccessToken  Purpose = "access_token"
	RefreshToken Purpose = "refresh_token"
)

// ErrUnknownKey: no public key for the kid, or it has expired.
var ErrUnknownKey = errors.New("署名鍵が見つかりません")

type signingKey struct {
	kid      string
	private  *rsa.PrivateKey
	rotateAt time.Time
}

type cachedKey struct {
	public    *rsa.PublicKey
	expiresAt *time.Time
}

type Keys struct {
	pool      *pgxpool.Pool
	purpose   Purpose
	lifespan  time.Duration // a new key is used for signing after this period
	verifyFor time.Duration // a replaced key still verifies tokens for this period (the token lifetime)
	now       func() time.Time

	mu      sync.Mutex
	current *signingKey
	cache   map[string]cachedKey
}

// lifespan is SECRET_KEY_LIFESPAN; tokenLifetime is the lifetime of this kind of token.
func NewKeys(pool *pgxpool.Pool, purpose Purpose, lifespan, tokenLifetime time.Duration) *Keys {
	return &Keys{
		pool: pool, purpose: purpose, lifespan: lifespan, verifyFor: tokenLifetime,
		now: time.Now, cache: map[string]cachedKey{},
	}
}

// signer creates a new key if there is none or the current one is too old.
func (k *Keys) signer(ctx context.Context) (*signingKey, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := k.now()
	if k.current != nil && now.Before(k.current.rotateAt) {
		return k.current, nil
	}

	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	kid := uuid.NewString()
	expiresAt := now.Add(k.lifespan + k.verifyFor)
	n, e := encodePublic(&private.PublicKey)
	if _, err := k.pool.Exec(ctx,
		`INSERT INTO signing_keys (kid, purpose, kty, alg, n, e, created_at, expires_at)
		 VALUES ($1, $2, 'RSA', 'RS256', $3, $4, $5, $6)`,
		kid, string(k.purpose), n, e, now, expiresAt); err != nil {
		return nil, err
	}
	k.current = &signingKey{kid: kid, private: private, rotateAt: now.Add(k.lifespan)}
	k.cache[kid] = cachedKey{public: &private.PublicKey, expiresAt: &expiresAt}
	return k.current, nil
}

// publicKey does not return expired keys.
func (k *Keys) publicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	now := k.now()
	k.mu.Lock()
	c, ok := k.cache[kid]
	k.mu.Unlock()
	if !ok {
		var n, e string
		err := k.pool.QueryRow(ctx,
			`SELECT n, e, expires_at FROM signing_keys WHERE kid = $1 AND purpose = $2`,
			kid, string(k.purpose)).Scan(&n, &e, &c.expiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnknownKey
		}
		if err != nil {
			return nil, err
		}
		if c.public, err = decodePublic(n, e); err != nil {
			return nil, ErrUnknownKey
		}
		k.mu.Lock()
		k.cache[kid] = c
		k.mu.Unlock()
	}
	if c.expiresAt != nil && !now.Before(*c.expiresAt) {
		return nil, ErrUnknownKey
	}
	return c.public, nil
}

var _ app.LegacyJWKSPort = (*Keys)(nil)

func (k *Keys) JWKS(ctx context.Context) (_ []app.JWK, err error) {
	defer derrors.Wrap(&err, "session.Keys.JWKS")
	rows, err := k.pool.Query(ctx,
		`SELECT kid, kty, alg, n, e FROM signing_keys
		  WHERE purpose = $1 AND (expires_at IS NULL OR expires_at > $2)
		  ORDER BY created_at, kid`, string(k.purpose), k.now())
	if err != nil {
		return nil, err
	}
	keys := []app.JWK{}
	for rows.Next() {
		j := app.JWK{Use: "sig"}
		if err := rows.Scan(&j.Kid, &j.Kty, &j.Alg, &j.N, &j.E); err != nil {
			return nil, err
		}
		keys = append(keys, j)
	}
	return keys, rows.Err()
}

func DeleteExpiredKeys(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, "DELETE FROM signing_keys WHERE expires_at <= now()")
	return err
}

func encodePublic(pub *rsa.PublicKey) (n, e string) {
	enc := base64.RawURLEncoding
	return enc.EncodeToString(pub.N.Bytes()), enc.EncodeToString(big.NewInt(int64(pub.E)).Bytes())
}

func decodePublic(n, e string) (*rsa.PublicKey, error) {
	enc := base64.RawURLEncoding
	nb, err := enc.DecodeString(n)
	if err != nil {
		return nil, err
	}
	eb, err := enc.DecodeString(e)
	if err != nil {
		return nil, err
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: int(new(big.Int).SetBytes(eb).Int64())}, nil
}
