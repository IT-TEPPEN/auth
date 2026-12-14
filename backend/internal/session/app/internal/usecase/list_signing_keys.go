package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ListSigningKeysUsecase: an administrator lists the keys with their purpose, state and schedule
// (GET /api/v3/signing-keys, K4-5, ADR-021 §8), to see what happened to them. Retired and revoked
// keys are listed too. Only a refusal is recorded in the audit log.
type ListSigningKeysUsecase struct{ deps ListSigningKeysDeps }

type ListSigningKeysDeps struct {
	SigningKeyRepository domain.SigningKeyRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ListSigningKeysInput struct {
	Actor principal.Principal
}

type ListSigningKeysOutput struct {
	Keys []ListedSigningKey // oldest first; every key, not paged (one is added every 30 days)
}

// ListedSigningKey never holds the private key.
type ListedSigningKey struct {
	Key   domain.SigningKey
	State domain.KeyState // at the time of the listing
}

func NewListSigningKeysUsecase(deps ListSigningKeysDeps) *ListSigningKeysUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ListSigningKeysUsecase{deps: deps}
}

func (u *ListSigningKeysUsecase) Run(ctx context.Context, in ListSigningKeysInput) (_ ListSigningKeysOutput, err error) {
	defer derrors.Wrap(&err, "session.ListSigningKeysUsecase.Run")
	if !in.Actor.IsAdmin() {
		return ListSigningKeysOutput{}, audit.Deny(ErrNotAllowedListSigningKeys, actionListSigningKeys, nil)
	}
	ring, err := u.deps.SigningKeyRepository.LoadKeyRing(ctx, domain.StandardAccessTokenKeys)
	if err != nil {
		return ListSigningKeysOutput{}, err
	}
	return ListSigningKeysOutput{Keys: listed(ring, u.deps.Now())}, nil
}

// listed are the ring's keys with their states at now.
func listed(ring domain.KeyRing, now time.Time) []ListedSigningKey {
	keys := make([]ListedSigningKey, 0, len(ring.Keys()))
	for _, key := range ring.Keys() {
		keys = append(keys, ListedSigningKey{Key: key, State: key.State(now)})
	}
	return keys
}
