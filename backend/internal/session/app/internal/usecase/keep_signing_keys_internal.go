package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// KeepSigningKeysInternalUsecase: the server keeps the keys of a purpose that it needs (ADR-021 §3). Every
// server runs it at startup and when it reloads the keys (every minute); one of them at a time
// adds the missing keys (the first key, or the next one when the next key has started signing),
// the others only read. Not an operation by a person: the audit log names the system.
type KeepSigningKeysInternalUsecase struct{ deps KeepSigningKeysInternalDeps }

type KeepSigningKeysInternalDeps struct {
	SigningKeyRepository domain.SigningKeyRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type KeepSigningKeysInternalInput struct {
	Purpose string
}

type KeepSigningKeysInternalOutput struct {
	Ring domain.KeyRing // with the keys added
}

func NewKeepSigningKeysInternalUsecase(deps KeepSigningKeysInternalDeps) *KeepSigningKeysInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &KeepSigningKeysInternalUsecase{deps: deps}
}

func (u *KeepSigningKeysInternalUsecase) Run(ctx context.Context, input KeepSigningKeysInternalInput) (_ KeepSigningKeysInternalOutput, err error) {
	defer derrors.Wrap(&err, "session.KeepSigningKeysInternalUsecase.Run")
	purpose, err := domain.ParseKeyPurpose(input.Purpose)
	if err != nil {
		return KeepSigningKeysInternalOutput{}, err
	}
	ring, err := addMissingKeys(ctx, u.deps.SigningKeyRepository, purpose, u.deps.Now())
	if err != nil {
		return KeepSigningKeysInternalOutput{}, err
	}
	return KeepSigningKeysInternalOutput{Ring: ring}, nil
}

// addMissingKeys adds the keys the ring of purpose lacks at now (a signing key, a next key) and
// returns the ring. It changes nothing when no key is missing.
func addMissingKeys(ctx context.Context, keys domain.SigningKeyRepository, purpose domain.KeyPurpose, now time.Time) (domain.KeyRing, error) {
	ring, err := keys.LoadKeyRing(ctx, purpose)
	if err != nil || !ring.NeedsKey(now) {
		return ring, err
	}
	err = keys.Update(ctx, purpose, now, func(_ context.Context, latest *domain.KeyRing, newKeyPair domain.NewKeyPair) error {
		// Another server may have added the keys in the meantime. At most two keys are missing: one
		// that signs and one that waits.
		for i := 0; i < 2 && latest.NeedsKey(now); i++ {
			id, public, err := newKeyPair()
			if err != nil {
				return err
			}
			if _, err := latest.AddKey(id, public, now); err != nil {
				return err
			}
		}
		ring = *latest
		return nil
	})
	if err != nil {
		return domain.KeyRing{}, err
	}
	return ring, nil
}
