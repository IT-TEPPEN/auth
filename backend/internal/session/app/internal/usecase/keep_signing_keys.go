package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// KeepSigningKeysUsecase: the server keeps the keys of a purpose that it needs (ADR-021 §3). Every
// server runs it at startup and when it reloads the keys (every minute); one of them at a time
// adds the missing keys (the first key, or the next one when the next key has started signing),
// the others only read. Not an operation by a person: the audit log names the system.
type KeepSigningKeysUsecase struct{ deps KeepSigningKeysDeps }

type KeepSigningKeysDeps struct {
	SigningKeyRepository domain.SigningKeyRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type KeepSigningKeysInput struct {
	Purpose domain.KeyPurpose
}

type KeepSigningKeysOutput struct {
	Ring domain.KeyRing // with the keys added
}

func NewKeepSigningKeysUsecase(deps KeepSigningKeysDeps) *KeepSigningKeysUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &KeepSigningKeysUsecase{deps: deps}
}

func (u *KeepSigningKeysUsecase) Run(ctx context.Context, input KeepSigningKeysInput) (_ KeepSigningKeysOutput, err error) {
	defer derrors.Wrap(&err, "session.KeepSigningKeysUsecase.Run")
	ring, err := u.deps.SigningKeyRepository.LoadKeyRing(ctx, input.Purpose)
	now := u.deps.Now()
	if err != nil || !ring.NeedsKey(now) {
		return KeepSigningKeysOutput{Ring: ring}, err
	}
	err = u.deps.SigningKeyRepository.Update(ctx, input.Purpose, now, func(latest *domain.KeyRing, newKeyPair domain.NewKeyPair) error {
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
		return KeepSigningKeysOutput{}, err
	}
	return KeepSigningKeysOutput{Ring: ring}, nil
}
