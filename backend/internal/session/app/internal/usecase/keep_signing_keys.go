package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// KeepSigningKeysUsecase: the server keeps the keys of a purpose that it needs (ADR-021 §3). Every
// server runs it at startup and when it reloads the keys (every minute); one of them at a time
// adds the missing keys (the first key, or the next one when the next key has started signing),
// the others only read. Not an operation by a person: the audit log names the system.
type KeepSigningKeysUsecase struct{ d KeepSigningKeysDeps }

type KeepSigningKeysDeps struct {
	Tx                   port.Transactor
	Locker               port.Locker
	Audit                port.AuditLog
	SigningKeyRepository domain.SigningKeyRepository
	SigningKeyPairs      port.SigningKeyPairs
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type KeepSigningKeysInput struct {
	Purpose domain.KeyPurpose
}

type KeepSigningKeysOutput struct {
	Ring domain.KeyRing // with the keys added
}

func NewKeepSigningKeysUsecase(d KeepSigningKeysDeps) *KeepSigningKeysUsecase {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &KeepSigningKeysUsecase{d: d}
}

func (u *KeepSigningKeysUsecase) Run(ctx context.Context, in KeepSigningKeysInput) (_ KeepSigningKeysOutput, err error) {
	defer derrors.Wrap(&err, "session.KeepSigningKeysUsecase.Run")
	ring, err := u.keep(ctx, in.Purpose)
	if err != nil {
		return KeepSigningKeysOutput{}, err
	}
	return KeepSigningKeysOutput{Ring: ring}, nil
}

func (u *KeepSigningKeysUsecase) keep(ctx context.Context, purpose domain.KeyPurpose) (domain.KeyRing, error) {
	ring, err := u.d.SigningKeyRepository.LoadKeyRing(ctx, purpose)
	if err != nil || !ring.NeedsKey(u.d.Now()) {
		return ring, err
	}
	err = u.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := u.d.Locker.Lock(ctx, signingKeyLock(purpose)); err != nil {
			return err
		}
		// Another server may have added the keys while this one waited for the lock.
		if ring, err = u.d.SigningKeyRepository.LoadKeyRing(ctx, purpose); err != nil {
			return err
		}
		now := u.d.Now()
		if !ring.NeedsKey(now) {
			return nil
		}
		// At most two keys are missing: one that signs and one that waits.
		for i := 0; i < 2 && ring.NeedsKey(now); i++ {
			id, public, err := u.d.SigningKeyPairs.Generate(ctx, purpose)
			if err != nil {
				return err
			}
			k, err := ring.AddKey(id, public, now)
			if err != nil {
				return err
			}
			if err := u.d.Audit.Record(ctx, keyCreated(k)); err != nil {
				return err
			}
		}
		if err := u.d.SigningKeyRepository.SaveKeyRing(ctx, ring); err != nil {
			return err
		}
		return u.d.SigningKeyPairs.Discard(ctx, unneededPrivateKeys(ring, now))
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
