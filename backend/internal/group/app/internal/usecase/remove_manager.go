package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// RemoveManagerUsecase: a manager or an administrator leaves a manager a member who does not
// manage the group (DELETE /api/v3/groups/{id}/managers/{account_id}), as long as an active manager
// is left.
type RemoveManagerUsecase struct{ deps MembershipDeps }

func NewRemoveManagerUsecase(deps MembershipDeps) *RemoveManagerUsecase {
	return &RemoveManagerUsecase{deps: withNow(deps)}
}

func (u *RemoveManagerUsecase) Run(ctx context.Context, in MembershipInput) (_ MembershipOutput, err error) {
	defer derrors.Wrap(&err, "group.RemoveManagerUsecase.Run")
	return changeMembership(ctx, u.deps, in, actionRemoveManager, domain.ErrNotManager,
		func(group *domain.Group, by, account domain.AccountID, now time.Time) error {
			if err := group.RemoveManager(by, account, now); err != nil {
				return err
			}
			return mustKeepActiveManager(ctx, u.deps.AccountStatusPort, group)
		})
}
