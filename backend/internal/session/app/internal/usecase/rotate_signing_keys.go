package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RotateSigningKeysUsecase: an administrator makes the next key sign now instead of waiting for
// the schedule (POST /api/v3/signing-keys/rotate, K4-5, ADR-021 §8). The current key verifies only:
// the tokens it signed stay valid until they expire. Then a new next key is made, as after a
// revocation (RevokeSigningKeyUsecase).
type RotateSigningKeysUsecase struct{ deps RotateSigningKeysDeps }

type RotateSigningKeysDeps struct {
	SigningKeyRepository domain.SigningKeyRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RotateSigningKeysInput struct {
	Actor principal.Principal
}

type RotateSigningKeysOutput struct {
	Keys []ListedSigningKey // every key after the rotation, oldest first
}

func NewRotateSigningKeysUsecase(deps RotateSigningKeysDeps) *RotateSigningKeysUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RotateSigningKeysUsecase{deps: deps}
}

func (u *RotateSigningKeysUsecase) Run(ctx context.Context, in RotateSigningKeysInput) (_ RotateSigningKeysOutput, err error) {
	defer derrors.Wrap(&err, "session.RotateSigningKeysUsecase.Run")
	if !in.Actor.IsAdmin() {
		return RotateSigningKeysOutput{}, audit.Deny(ErrNotAllowedRotateSigningKeys, actionRotateSigningKeys, nil)
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RotateSigningKeysOutput{}, err
	}
	now := u.deps.Now()
	err = u.deps.SigningKeyRepository.Update(ctx, domain.StandardAccessTokenKeys, now,
		func(_ context.Context, ring *domain.KeyRing, _ domain.NewKeyPair) error { return ring.Rotate(by, now) })
	if err != nil {
		return RotateSigningKeysOutput{}, err
	}
	ring, err := addMissingKeys(ctx, u.deps.SigningKeyRepository, domain.StandardAccessTokenKeys, now)
	if err != nil {
		slog.ErrorContext(ctx, "入れ替えのあとの新しい署名の鍵を作れません。1 分以内に作り直します", slog.Any("error", err))
		if ring, err = u.deps.SigningKeyRepository.LoadKeyRing(ctx, domain.StandardAccessTokenKeys); err != nil {
			return RotateSigningKeysOutput{}, err
		}
	}
	return RotateSigningKeysOutput{Keys: listed(ring, now)}, nil
}
