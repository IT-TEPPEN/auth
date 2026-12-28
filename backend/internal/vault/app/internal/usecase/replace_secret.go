package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// ReplaceSecretUsecase: a member of the owning group puts a new version of the secret in an item
// (POST /api/v3/secrets/{id}/versions, ADR-016 §6). The version before stays, to go back to.
type ReplaceSecretUsecase struct{ deps ReplaceSecretDeps }

type ReplaceSecretDeps struct {
	ItemRepository    domain.ItemRepository
	GroupPort         port.GroupPort
	SSHKeyCheckerPort port.SSHKeyCheckerPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ReplaceSecretInput struct {
	Actor   principal.Principal
	ItemID  string // from the path
	Secrets map[string]string
	// ExpiresAt is when the new secret stops working, if it does.
	ExpiresAt *time.Time
}

type ReplaceSecretOutput struct {
	Item *domain.Item
}

func NewReplaceSecretUsecase(deps ReplaceSecretDeps) *ReplaceSecretUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ReplaceSecretUsecase{deps: deps}
}

func (u *ReplaceSecretUsecase) Run(ctx context.Context, in ReplaceSecretInput) (_ ReplaceSecretOutput, err error) {
	defer derrors.Wrap(&err, "vault.ReplaceSecretUsecase.Run")
	secret, err := domain.NewSecretFields(in.Secrets)
	if err != nil {
		return ReplaceSecretOutput{}, err
	}
	var expiresAt *time.Time
	if in.ExpiresAt != nil {
		at := in.ExpiresAt.UTC()
		expiresAt = &at
	}
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return ReplaceSecretOutput{}, domain.ErrItemNotFound
	}
	var changed *domain.Item
	err = u.deps.ItemRepository.Update(ctx, id, func(ctx context.Context, item *domain.Item) error {
		by, err := mayChange(ctx, u.deps.GroupPort, in.Actor, item, port.Member, ErrNotAllowedReplaceSecret, actionReplaceSecret)
		if err != nil {
			return err
		}
		changed = item
		if err := checkSSHKeys(ctx, u.deps.SSHKeyCheckerPort, item.Kind(), nil, secret); err != nil {
			return err
		}
		return item.Replace(by, secret, expiresAt, u.deps.Now())
	})
	return ReplaceSecretOutput{Item: changed}, err
}
