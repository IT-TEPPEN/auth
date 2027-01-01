package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// RotateSecretUsecase: a member of the owning group has the auth app replace the secret with one it
// makes, downstream and in the item (POST /api/v3/secrets/{id}/rotate, ADR-016 §9).
type RotateSecretUsecase struct{ deps RotateSecretDeps }

type RotateSecretDeps struct {
	ItemRepository       domain.ItemRepository
	GroupPort            GroupPort
	PostgresPasswordPort PostgresPasswordPort
	AuditLogPort         AuditLogPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RotateSecretInput struct {
	Actor  principal.Principal
	ItemID string // from the path
}

type RotateSecretOutput struct {
	Item *domain.Item
}

func NewRotateSecretUsecase(deps RotateSecretDeps) *RotateSecretUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RotateSecretUsecase{deps: deps}
}

func (u *RotateSecretUsecase) Run(ctx context.Context, in RotateSecretInput) (_ RotateSecretOutput, err error) {
	defer derrors.Wrap(&err, "vault.RotateSecretUsecase.Run")
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return RotateSecretOutput{}, domain.ErrItemNotFound
	}
	item, err := u.deps.ItemRepository.Find(ctx, id)
	if err != nil {
		return RotateSecretOutput{}, err
	}
	if item == nil {
		return RotateSecretOutput{}, domain.ErrItemNotFound
	}
	by, err := mayChange(ctx, u.deps.GroupPort, in.Actor, item, Member, ErrNotAllowedReplaceSecret, actionRotateSecret)
	if err != nil {
		return RotateSecretOutput{}, err
	}
	if err := item.CheckRotatable(); err != nil {
		return RotateSecretOutput{}, err
	}
	rotated, err := rotation{
		items: u.deps.ItemRepository, passwords: u.deps.PostgresPasswordPort, auditLog: u.deps.AuditLogPort, now: u.deps.Now,
	}.run(ctx, by, item)
	return RotateSecretOutput{Item: rotated}, err
}
