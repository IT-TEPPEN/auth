package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type SigningKeyDeps struct {
	Tx     port.Transactor
	Locker port.Locker
	Audit  port.AuditLog
	Keys   domain.SigningKeyRepository
	Pairs  port.SigningKeyPairs
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// SigningKeys keeps the standard-format keys of each purpose in order (ADR-021).
type SigningKeys struct{ d SigningKeyDeps }

func NewSigningKeys(d SigningKeyDeps) *SigningKeys {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &SigningKeys{d: d}
}

// Ensure returns the ring of purpose after adding the keys it lacks (the first key, or the next
// one when the next key has started signing). Every server calls it when it reloads the keys; one
// of them at a time adds keys, the others only read.
func (s *SigningKeys) Ensure(ctx context.Context, purpose domain.KeyPurpose) (_ domain.KeyRing, err error) {
	defer derrors.Wrap(&err, "session.SigningKeys.Ensure")
	ring, err := s.d.Keys.LoadKeyRing(ctx, purpose)
	if err != nil || !ring.NeedsKey(s.d.Now()) {
		return ring, err
	}
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Locker.Lock(ctx, signingKeyLock(purpose)); err != nil {
			return err
		}
		// Another server may have added the keys while this one waited for the lock.
		if ring, err = s.d.Keys.LoadKeyRing(ctx, purpose); err != nil {
			return err
		}
		now := s.d.Now()
		if !ring.NeedsKey(now) {
			return nil
		}
		// At most two keys are missing: one that signs and one that waits.
		for i := 0; i < 2 && ring.NeedsKey(now); i++ {
			id, public, err := s.d.Pairs.Generate(ctx, purpose)
			if err != nil {
				return err
			}
			k, err := ring.AddKey(id, public, now)
			if err != nil {
				return err
			}
			if err := s.d.Audit.Record(ctx, keyCreated(k)); err != nil {
				return err
			}
		}
		if err := s.d.Keys.SaveKeyRing(ctx, ring); err != nil {
			return err
		}
		return s.d.Pairs.Discard(ctx, unneededPrivateKeys(ring, now))
	})
	if err != nil {
		return domain.KeyRing{}, err
	}
	return ring, nil
}

// The keys of one purpose change one server at a time.
func signingKeyLock(purpose domain.KeyPurpose) string { return "signing-keys:" + purpose.String() }

func unneededPrivateKeys(ring domain.KeyRing, now time.Time) []domain.KeyID {
	var ids []domain.KeyID
	for _, k := range ring.Keys() {
		if !k.NeedsPrivateKey(now) {
			ids = append(ids, k.ID())
		}
	}
	return ids
}

// keyCreated is recorded with the system as the actor: keys are added on schedule, not by a person.
func keyCreated(k domain.SigningKey) audit.Event {
	return audit.Event{
		Actor:  audit.SystemActor,
		Action: actionCreateSigningKey,
		Target: &audit.Target{Type: "signing_keys", ID: k.ID().String()},
		Result: audit.Success,
		Details: map[string]any{
			"purpose":       k.Purpose().String(),
			"signing_from":  k.SigningFrom(),
			"signing_until": k.SigningUntil(),
		},
	}
}
