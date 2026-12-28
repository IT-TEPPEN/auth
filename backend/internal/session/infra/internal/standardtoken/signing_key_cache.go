package standardtoken

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// SigningKeyCache holds the keys as of the last Reload, private halves opened. Between
// reloads neither the database nor KMS is needed (ADR-021 §2), and the next key takes over on time.
type SigningKeyCache struct {
	repository *PostgresSigningKeyRepository
	purpose    domain.KeyPurpose
	now        func() time.Time

	// reloading keeps an older ring from replacing a newer one.
	reloading sync.Mutex
	mu        sync.RWMutex
	ring      *domain.KeyRing // nil until the first Reload
	opened    map[domain.KeyID]*rsa.PrivateKey
}

// now defaults to time.Now; tests replace it.
func NewSigningKeyCache(repository *PostgresSigningKeyRepository, purpose domain.KeyPurpose, now func() time.Time) *SigningKeyCache {
	if now == nil {
		now = time.Now
	}
	return &SigningKeyCache{repository: repository, purpose: purpose, now: now}
}

var (
	errNoSigningKey  = errors.New("署名に使う鍵がありません")
	errKeyNotOpened  = errors.New("署名に使う秘密鍵を復号できていません")
	errUnknownKey    = errors.New("署名の鍵が見つかりません")
	errKeysNotLoaded = errors.New("署名の鍵をまだ読み込めていません")
)

// Reload takes over the stored keys. A private half that does not open is reported, and does not
// keep the others, or a revocation, from taking effect. If the keys cannot be read, the ones
// loaded before stay.
func (c *SigningKeyCache) Reload(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.SigningKeyCache.Reload")
	c.reloading.Lock()
	defer c.reloading.Unlock()
	ring, err := c.repository.LoadKeyRing(ctx, c.purpose)
	if err != nil {
		return err
	}
	now := c.now()
	opened := map[domain.KeyID]*rsa.PrivateKey{}
	var failed []error
	for _, key := range ring.Keys() {
		if !key.NeedsPrivateKey(now) {
			continue
		}
		private, ok := c.opened[key.ID()]
		if !ok {
			if private, err = c.repository.openPrivateKey(ctx, key); err != nil {
				failed = append(failed, fmt.Errorf("kid %s: %w", key.ID(), err))
				continue
			}
		}
		opened[key.ID()] = private
	}
	c.mu.Lock()
	c.ring, c.opened = ring, opened
	c.mu.Unlock()
	return errors.Join(failed...)
}

// openedKey is a key with its private half, to sign with.
type openedKey struct {
	kid       domain.KeyID
	algorithm string
	private   *rsa.PrivateKey
}

// signing is the key to sign with now.
func (c *SigningKeyCache) signing() (openedKey, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ring == nil {
		return openedKey{}, errNoSigningKey
	}
	key, ok := c.ring.Signing(c.now())
	if !ok {
		return openedKey{}, errNoSigningKey
	}
	private, ok := c.opened[key.ID()]
	if !ok {
		return openedKey{}, errKeyNotOpened
	}
	return openedKey{kid: key.ID(), algorithm: key.PublicKey().Algorithm(), private: private}, nil
}

// verifying returns errUnknownKey for a kid it does not know or no longer accepts, and
// errKeysNotLoaded if it cannot tell.
func (c *SigningKeyCache) verifying(kid string) (domain.SigningPublicKey, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ring == nil {
		return domain.SigningPublicKey{}, errKeysNotLoaded
	}
	id, err := domain.NewKeyID(kid)
	if err != nil {
		return domain.SigningPublicKey{}, errUnknownKey
	}
	key, ok := c.ring.Verifier(id, c.now())
	if !ok {
		return domain.SigningPublicKey{}, errUnknownKey
	}
	return key.PublicKey(), nil
}

// sign returns the JWS signature of signingInput (RFC 7515 §5.1), not yet base64url-encoded.
func (k openedKey) sign(signingInput []byte) ([]byte, error) {
	digest := sha256.Sum256(signingInput)
	return rsa.SignPKCS1v15(rand.Reader, k.private, crypto.SHA256, digest[:])
}
