package token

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

// StoredKeys is where the standard-format keys are kept (internal/signingkey).
type StoredKeys interface {
	LoadKeyRing(ctx context.Context, purpose domain.KeyPurpose) (domain.KeyRing, error)
	OpenPrivateKey(ctx context.Context, key domain.SigningKey) (*rsa.PrivateKey, error)
}

var _ StandardKeys = (*LoadedKeys)(nil)

// LoadedKeys signs and verifies with the keys as of the last Reload, private halves opened. Between
// reloads neither the database nor KMS is needed (ADR-021 §2), and the next key takes over on time.
type LoadedKeys struct {
	stored  StoredKeys
	purpose domain.KeyPurpose
	now     func() time.Time

	// reloading keeps an older ring from replacing a newer one.
	reloading sync.Mutex
	mu        sync.RWMutex
	ring      domain.KeyRing
	opened    map[domain.KeyID]*rsa.PrivateKey
}

// now defaults to time.Now; tests replace it.
func NewLoadedKeys(stored StoredKeys, purpose domain.KeyPurpose, now func() time.Time) *LoadedKeys {
	if now == nil {
		now = time.Now
	}
	return &LoadedKeys{stored: stored, purpose: purpose, now: now}
}

var (
	errNoSigningKey = errors.New("署名に使う鍵がありません")
	errKeyNotOpened = errors.New("署名に使う秘密鍵を復号できていません")
)

// Reload takes over the stored keys. A private half that does not open is reported, and does not
// keep the others, or a revocation, from taking effect. If the keys cannot be read, the ones
// loaded before stay.
func (k *LoadedKeys) Reload(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.LoadedKeys.Reload")
	k.reloading.Lock()
	defer k.reloading.Unlock()
	ring, err := k.stored.LoadKeyRing(ctx, k.purpose)
	if err != nil {
		return err
	}
	now := k.now()
	opened := map[domain.KeyID]*rsa.PrivateKey{}
	var failed []error
	for _, key := range ring.Keys() {
		if !key.NeedsPrivateKey(now) {
			continue
		}
		private, ok := k.opened[key.ID()]
		if !ok {
			if private, err = k.stored.OpenPrivateKey(ctx, key); err != nil {
				failed = append(failed, fmt.Errorf("kid %s: %w", key.ID(), err))
				continue
			}
		}
		opened[key.ID()] = private
	}
	k.mu.Lock()
	k.ring, k.opened = ring, opened
	k.mu.Unlock()
	return errors.Join(failed...)
}

func (k *LoadedKeys) Signer(context.Context) (_ Signer, err error) {
	defer derrors.Wrap(&err, "session.LoadedKeys.Signer")
	k.mu.RLock()
	defer k.mu.RUnlock()
	key, ok := k.ring.Signing(k.now())
	if !ok {
		return nil, errNoSigningKey
	}
	private, ok := k.opened[key.ID()]
	if !ok {
		return nil, errKeyNotOpened
	}
	return rs256Signer{kid: key.ID(), algorithm: key.PublicKey().Algorithm(), private: private}, nil
}

func (k *LoadedKeys) PublicKey(_ context.Context, kid string) (_ crypto.PublicKey, _ string, err error) {
	defer derrors.Wrap(&err, "session.LoadedKeys.PublicKey")
	id, err := domain.NewKeyID(kid)
	if err != nil {
		return nil, "", ErrUnknownKey
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	key, ok := k.ring.Verifier(id, k.now())
	if !ok {
		return nil, "", ErrUnknownKey
	}
	return key.PublicKey().RSA(), key.PublicKey().Algorithm(), nil
}

type rs256Signer struct {
	kid       domain.KeyID
	algorithm string
	private   *rsa.PrivateKey
}

func (s rs256Signer) KeyID() string     { return s.kid.String() }
func (s rs256Signer) Algorithm() string { return s.algorithm }
func (s rs256Signer) Sign(_ context.Context, signingInput []byte) (_ []byte, err error) {
	defer derrors.Wrap(&err, "session.rs256Signer.Sign")
	digest := sha256.Sum256(signingInput)
	return rsa.SignPKCS1v15(rand.Reader, s.private, crypto.SHA256, digest[:])
}
