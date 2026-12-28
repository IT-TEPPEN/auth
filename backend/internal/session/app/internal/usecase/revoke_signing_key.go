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

// RevokeSigningKeyUsecase: an administrator stops a leaked key at once (POST
// /api/v3/signing-keys/{kid}/revoke, K4-5, ADR-021 §4 and §8). If it was signing, the next key
// signs in its place; then a new next key is made.
//
// The revocation is stored first and on its own: it needs neither KMS nor a new key, so it stands
// when a new key cannot be made (KMS unreachable). KeepSigningKeysInternalUsecase then makes the key within a
// minute.
type RevokeSigningKeyUsecase struct{ deps RevokeSigningKeyDeps }

type RevokeSigningKeyDeps struct {
	SigningKeyRepository domain.SigningKeyRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RevokeSigningKeyInput struct {
	Actor principal.Principal
	KeyID string // the kid from the path
}

type RevokeSigningKeyOutput struct {
	Keys []ListedSigningKey // every key after the revocation, oldest first
}

func NewRevokeSigningKeyUsecase(deps RevokeSigningKeyDeps) *RevokeSigningKeyUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RevokeSigningKeyUsecase{deps: deps}
}

func (u *RevokeSigningKeyUsecase) Run(ctx context.Context, in RevokeSigningKeyInput) (_ RevokeSigningKeyOutput, err error) {
	defer derrors.Wrap(&err, "session.RevokeSigningKeyUsecase.Run")
	if !in.Actor.IsAdmin() {
		return RevokeSigningKeyOutput{}, audit.Deny(ErrNotAllowedRevokeSigningKey, actionRevokeSigningKey, signingKeyTarget(in.KeyID))
	}
	id, err := domain.NewKeyID(in.KeyID)
	if err != nil {
		return RevokeSigningKeyOutput{}, domain.ErrUnknownSigningKey
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RevokeSigningKeyOutput{}, err
	}
	now := u.deps.Now()
	err = u.deps.SigningKeyRepository.Update(ctx, domain.StandardAccessTokenKeys, now,
		func(_ context.Context, ring *domain.KeyRing, _ domain.NewKeyPair) error {
			_, err := ring.Revoke(by, id, now)
			return err
		})
	if err != nil {
		return RevokeSigningKeyOutput{}, err
	}
	ring, err := addMissingKeys(ctx, u.deps.SigningKeyRepository, domain.StandardAccessTokenKeys, now)
	if err != nil {
		slog.ErrorContext(ctx, "失効のあとの新しい署名の鍵を作れません。1 分以内に作り直します", slog.Any("error", err))
		if ring, err = u.deps.SigningKeyRepository.LoadKeyRing(ctx, domain.StandardAccessTokenKeys); err != nil {
			return RevokeSigningKeyOutput{}, err
		}
	}
	return RevokeSigningKeyOutput{Keys: listed(ring, now)}, nil
}
