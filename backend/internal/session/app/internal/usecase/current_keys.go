package usecase

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// KeyReloadInterval is how often a server reads the keys again. A revocation reaches every
// server within it (ADR-021 §4).
const KeyReloadInterval = time.Minute

// currentKeys is one server's view of the keys of a purpose: the ring, read again every
// KeyReloadInterval (adding missing keys with Ensure), and the opened private halves of the keys
// that sign or will.
type currentKeys struct {
	keys    *SigningKeys
	purpose domain.KeyPurpose

	mu       sync.Mutex
	ring     domain.KeyRing
	loadedAt time.Time // zero until the first load
	signers  map[domain.KeyID]port.Signer
}

func newCurrentKeys(keys *SigningKeys, purpose domain.KeyPurpose) *currentKeys {
	return &currentKeys{keys: keys, purpose: purpose, signers: map[domain.KeyID]port.Signer{}}
}

// ErrNoSigningKey means the ring has no key that signs now, which Ensure prevents; seen only if
// keys were changed by hand.
var ErrNoSigningKey = errors.New("署名に使う鍵がありません")

func (c *currentKeys) signer(ctx context.Context) (port.Signer, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now, err := c.reload(ctx)
	if err != nil {
		return nil, err
	}
	k, ok := c.ring.Signing(now)
	if !ok {
		return nil, ErrNoSigningKey
	}
	if signer, ok := c.signers[k.ID()]; ok {
		return signer, nil
	}
	signer, err := c.keys.d.Pairs.Signer(ctx, k.ID(), c.purpose)
	if err != nil {
		return nil, err
	}
	c.signers[k.ID()] = signer
	return signer, nil
}

// publicKey returns domain.ErrUnknownSigningKey for a kid that is not published (unknown, retired
// or revoked).
func (c *currentKeys) publicKey(ctx context.Context, kid domain.KeyID) (domain.SigningPublicKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now, err := c.reload(ctx)
	if err != nil {
		return domain.SigningPublicKey{}, err
	}
	// An unknown kid does not trigger a reload: a new key is published a day before it signs, so
	// reloading would only let anyone make this server hit the database at will.
	k, ok := c.ring.Verifier(kid, now)
	if !ok {
		return domain.SigningPublicKey{}, domain.ErrUnknownSigningKey
	}
	return k.PublicKey(), nil
}

func (c *currentKeys) published(ctx context.Context) ([]domain.SigningKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now, err := c.reload(ctx)
	if err != nil {
		return nil, err
	}
	return c.ring.Published(now), nil
}

// reload reads the ring again once KeyReloadInterval has passed and forgets the opened keys that
// no longer sign. It returns the time to judge the keys by. c.mu is held.
func (c *currentKeys) reload(ctx context.Context) (time.Time, error) {
	now := c.keys.d.Now()
	if !c.loadedAt.IsZero() && now.Sub(c.loadedAt) < KeyReloadInterval {
		return now, nil
	}
	ring, err := c.keys.Ensure(ctx, c.purpose)
	if err != nil {
		return now, err
	}
	c.ring, c.loadedAt = ring, now
	for id := range c.signers {
		k, ok := findKey(ring, id)
		if !ok || !k.NeedsPrivateKey(now) {
			delete(c.signers, id)
		}
	}
	return now, nil
}

func findKey(ring domain.KeyRing, id domain.KeyID) (domain.SigningKey, bool) {
	for _, k := range ring.Keys() {
		if k.ID() == id {
			return k, true
		}
	}
	return domain.SigningKey{}, false
}
