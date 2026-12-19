package usecase

import (
	"context"
	"slices"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// ListItemsUsecase: a person lists the items of the groups they are in, and the items shared with
// those groups; an administrator lists every item (GET /api/v3/secrets). No secret is in the list.
type ListItemsUsecase struct{ deps ListItemsDeps }

type ListItemsDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
}

type ListItemsInput struct {
	Actor principal.Principal
	// GroupID, if not empty, keeps only the items that group owns or is shared: those its system
	// users may use (ADR-016 §7).
	GroupID string
}

type ListItemsOutput struct {
	Items []*domain.Item // oldest first
}

func NewListItemsUsecase(deps ListItemsDeps) *ListItemsUsecase { return &ListItemsUsecase{deps: deps} }

func (u *ListItemsUsecase) Run(ctx context.Context, in ListItemsInput) (_ ListItemsOutput, err error) {
	defer derrors.Wrap(&err, "vault.ListItemsUsecase.Run")
	if !in.Actor.IsUser() {
		return ListItemsOutput{}, nil
	}
	if in.Actor.IsAdmin() && in.GroupID == "" {
		items, err := u.deps.ItemRepository.List(ctx)
		return ListItemsOutput{Items: items}, err
	}
	groups := []string{in.GroupID}
	if !in.Actor.IsAdmin() {
		if groups, err = u.deps.GroupPort.GroupsOf(ctx, in.Actor.AccountID()); err != nil {
			return ListItemsOutput{}, err
		}
		if in.GroupID != "" {
			groups = slices.DeleteFunc(groups, func(g string) bool { return g != in.GroupID })
		}
	}
	ids := make([]domain.GroupID, 0, len(groups))
	for _, g := range groups {
		if id, err := domain.NewGroupID(g); err == nil {
			ids = append(ids, id)
		}
	}
	items, err := u.deps.ItemRepository.ListOwnedOrSharedWith(ctx, ids)
	return ListItemsOutput{Items: items}, err
}
