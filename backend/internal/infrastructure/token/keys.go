// Package token は、JWT の署名鍵とトークンの発行・検証を扱う。
//
// Python 版と同じく、秘密鍵はメモリにだけ持ち、公開鍵を signing_keys に保存する。
// 検証は保存した公開鍵で行うので、サーバーが複数台でも、再起動しても、発行済みのトークンを検証できる。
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
)

// Purpose は鍵の用途。
type Purpose string

const (
	AccessToken  Purpose = "access_token"
	RefreshToken Purpose = "refresh_token"
)

// ErrUnknownKey は、kid の公開鍵がない（期限切れを含む）ときのエラー。
var ErrUnknownKey = errors.New("署名鍵が見つかりません")

// JWK は公開鍵（JWKS で返す形）。
type JWK struct {
	Use string `json:"use"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
}

type signingKey struct {
	kid      string
	private  *rsa.PrivateKey
	rotateAt time.Time
}

type cachedKey struct {
	public    *rsa.PublicKey
	expiresAt *time.Time
}

// Keys は、1 つの用途の署名鍵を管理する。
type Keys struct {
	pool      *pgxpool.Pool
	purpose   Purpose
	lifespan  time.Duration // この期間ごとに新しい鍵で署名する
	verifyFor time.Duration // 鍵を作り直した後も、この期間は検証に使う（トークンの有効期間）
	now       func() time.Time

	mu      sync.Mutex
	current *signingKey
	cache   map[string]cachedKey
}

// NewKeys は Keys を作る。
// lifespan は SECRET_KEY_LIFESPAN、tokenLifetime はその用途のトークンの有効期間。
func NewKeys(pool *pgxpool.Pool, purpose Purpose, lifespan, tokenLifetime time.Duration) *Keys {
	return &Keys{
		pool: pool, purpose: purpose, lifespan: lifespan, verifyFor: tokenLifetime,
		now: time.Now, cache: map[string]cachedKey{},
	}
}

// signer は署名に使う鍵を返す。まだないか、作り直す時期を過ぎていれば作る。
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

// publicKey は、kid の公開鍵を返す。期限切れの鍵は返さない。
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

// JWKS は、検証に使える公開鍵の一覧を返す。
func (k *Keys) JWKS(ctx context.Context) ([]JWK, error) {
	rows, err := k.pool.Query(ctx,
		`SELECT kid, kty, alg, n, e FROM signing_keys
		  WHERE purpose = $1 AND (expires_at IS NULL OR expires_at > $2)
		  ORDER BY created_at, kid`, string(k.purpose), k.now())
	if err != nil {
		return nil, err
	}
	keys := []JWK{}
	for rows.Next() {
		j := JWK{Use: "sig"}
		if err := rows.Scan(&j.Kid, &j.Kty, &j.Alg, &j.N, &j.E); err != nil {
			return nil, err
		}
		keys = append(keys, j)
	}
	return keys, rows.Err()
}

// DeleteExpiredKeys は、期限切れの公開鍵を消す。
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
