package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// SuspendGroupItemsUsecase suspends every item of groups left without an active manager, when an
// administrator forces their only manager out (ADR-016 §4). Nothing is deleted: an administrator
// puts in a new manager, who resumes the items.
// errNotAnAdministrator: a mistake of the caller, cmd/server, which runs it for the administrator who
// forced the manager out. No person reaches it.
var errNotAnAdministrator = errors.New("管理者権限を持つユーザーだけが、グループの項目をまとめて停止できます")

type SuspendGroupItemsUsecase struct{ deps SuspendGroupItemsDeps }

type SuspendGroupItemsDeps struct {
	ItemRepository domain.ItemRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type SuspendGroupItemsInput struct {
	// Actor is the administrator who forced the manager out.
	Actor    principal.Principal
	GroupIDs []string
}

type SuspendGroupItemsOutput struct {
	// ItemIDs are the items suspended now; those suspended already are left as they are.
	ItemIDs []string
}

func NewSuspendGroupItemsUsecase(deps SuspendGroupItemsDeps) *SuspendGroupItemsUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &SuspendGroupItemsUsecase{deps: deps}
}

func (u *SuspendGroupItemsUsecase) Run(ctx context.Context, in SuspendGroupItemsInput) (_ SuspendGroupItemsOutput, err error) {
	defer derrors.Wrap(&err, "vault.SuspendGroupItemsUsecase.Run")
	if !in.Actor.IsAdmin() {
		return SuspendGroupItemsOutput{}, errNotAnAdministrator
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return SuspendGroupItemsOutput{}, err
	}
	groups := make([]domain.GroupID, 0, len(in.GroupIDs))
	for _, g := range in.GroupIDs {
		id, err := domain.NewGroupID(g)
		if err != nil {
			return SuspendGroupItemsOutput{}, err
		}
		groups = append(groups, id)
	}
	items, err := u.deps.ItemRepository.ListOf(ctx, groups)
	if err != nil {
		return SuspendGroupItemsOutput{}, err
	}
	out := SuspendGroupItemsOutput{ItemIDs: []string{}}
	for _, item := range items {
		if item.Status() == domain.StatusSuspended {
			continue
		}
		err := u.deps.ItemRepository.Update(ctx, item.ID(), func(_ context.Context, item *domain.Item) error {
			item.SetActive(by, false, u.deps.Now())
			return nil
		})
		if err != nil {
			return SuspendGroupItemsOutput{}, err
		}
		out.ItemIDs = append(out.ItemIDs, item.ID().String())
	}
	return out, nil
}
