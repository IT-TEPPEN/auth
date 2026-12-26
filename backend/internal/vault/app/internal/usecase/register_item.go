package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// RegisterItemUsecase: a member of a group registers an item in it (POST /api/v3/secrets, ADR-016 §6).
// The secret is only written: no answer shows it.
type RegisterItemUsecase struct{ deps RegisterItemDeps }

type RegisterItemDeps struct {
	ItemRepository    domain.ItemRepository
	GroupPort         port.GroupPort
	SSHKeyCheckerPort port.SSHKeyCheckerPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RegisterItemInput struct {
	Actor      principal.Principal
	GroupID    string
	Kind       string
	Name       string
	Tags       []string
	Usage      string
	Attributes map[string]string
	Secrets    map[string]string
	// ExpiresAt is when the secret stops working, if it does (a token's expiry).
	ExpiresAt *time.Time
}

type RegisterItemOutput struct {
	Item *domain.Item
}

func NewRegisterItemUsecase(deps RegisterItemDeps) *RegisterItemUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RegisterItemUsecase{deps: deps}
}

func (u *RegisterItemUsecase) Run(ctx context.Context, in RegisterItemInput) (_ RegisterItemOutput, err error) {
	defer derrors.Wrap(&err, "vault.RegisterItemUsecase.Run")
	values, err := validateItem(in)
	if err != nil {
		return RegisterItemOutput{}, err
	}
	if err := checkSSHKeys(ctx, u.deps.SSHKeyCheckerPort, values.Kind, values.Attributes.Map(), values.Secrets); err != nil {
		return RegisterItemOutput{}, err
	}
	allowed, found, err := can(ctx, u.deps.GroupPort, in.Actor, values.GroupID, port.Member)
	switch {
	case err != nil:
		return RegisterItemOutput{}, err
	case !found:
		return RegisterItemOutput{}, ErrGroupNotFound
	case !allowed:
		return RegisterItemOutput{}, audit.Deny(ErrNotAllowedRegisterItem, actionCreateItem, groupTarget(values.GroupID))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RegisterItemOutput{}, err
	}
	id, err := u.deps.ItemRepository.NextID(ctx)
	if err != nil {
		return RegisterItemOutput{}, err
	}
	item, err := domain.NewItem(id, values, by, u.deps.Now())
	if err != nil {
		return RegisterItemOutput{}, err
	}
	if err := u.deps.ItemRepository.Create(ctx, item); err != nil {
		return RegisterItemOutput{}, err
	}
	return RegisterItemOutput{Item: item}, nil
}
