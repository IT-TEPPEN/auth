package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// SuspendGroupItemsInternalUsecase suspends every item of groups left without an active manager, when
// an administrator forces their only manager out (ADR-016 §4). Nothing is deleted: an administrator
// puts in a new manager, who resumes the items.
type SuspendGroupItemsInternalUsecase struct{ deps SuspendGroupItemsInternalDeps }

type SuspendGroupItemsInternalDeps struct {
	ItemRepository domain.ItemRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type SuspendGroupItemsInternalInput struct {
	ActorID  int64 // of the administrator
	GroupIDs []string
}

type SuspendGroupItemsInternalOutput struct {
	// ItemIDs are the items suspended now; those suspended already are left as they are.
	ItemIDs []string
}

func NewSuspendGroupItemsInternalUsecase(deps SuspendGroupItemsInternalDeps) *SuspendGroupItemsInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &SuspendGroupItemsInternalUsecase{deps: deps}
}

func (u *SuspendGroupItemsInternalUsecase) Run(ctx context.Context, in SuspendGroupItemsInternalInput) (_ SuspendGroupItemsInternalOutput, err error) {
	defer derrors.Wrap(&err, "vault.SuspendGroupItemsInternalUsecase.Run")
	by, err := domain.NewAccountID(in.ActorID)
	if err != nil {
		return SuspendGroupItemsInternalOutput{}, err
	}
	groups := make([]domain.GroupID, 0, len(in.GroupIDs))
	for _, g := range in.GroupIDs {
		id, err := domain.NewGroupID(g)
		if err != nil {
			return SuspendGroupItemsInternalOutput{}, err
		}
		groups = append(groups, id)
	}
	items, err := u.deps.ItemRepository.ListOf(ctx, groups)
	if err != nil {
		return SuspendGroupItemsInternalOutput{}, err
	}
	out := SuspendGroupItemsInternalOutput{ItemIDs: []string{}}
	for _, item := range items {
		if item.Status() == domain.StatusSuspended {
			continue
		}
		err := u.deps.ItemRepository.Update(ctx, item.ID(), func(_ context.Context, item *domain.Item) error {
			item.SetActive(by, false, u.deps.Now())
			return nil
		})
		if err != nil {
			return SuspendGroupItemsInternalOutput{}, err
		}
		out.ItemIDs = append(out.ItemIDs, item.ID().String())
	}
	return out, nil
}
