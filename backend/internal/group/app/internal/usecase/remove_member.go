package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// RemoveMemberUsecase: a manager or an administrator takes a person out of a group, and off its
// managers (DELETE /api/v3/groups/{id}/members/{account_id}). Managers may take themselves out, as
// long as an active manager is left.
type RemoveMemberUsecase struct{ deps MembershipDeps }

func NewRemoveMemberUsecase(deps MembershipDeps) *RemoveMemberUsecase {
	return &RemoveMemberUsecase{deps: withNow(deps)}
}

func (u *RemoveMemberUsecase) Run(ctx context.Context, in MembershipInput) (_ MembershipOutput, err error) {
	defer derrors.Wrap(&err, "group.RemoveMemberUsecase.Run")
	return changeMembership(ctx, u.deps, in, actionRemoveMember, domain.ErrNotMember,
		func(group *domain.Group, by, account domain.AccountID, now time.Time) error {
			if err := group.RemoveMember(by, account, now); err != nil {
				return err
			}
			return mustKeepActiveManager(ctx, u.deps.AccountStatusPort, group)
		})
}
