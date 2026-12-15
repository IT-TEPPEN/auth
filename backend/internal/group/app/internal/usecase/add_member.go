package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// AddMemberUsecase: a manager or an administrator adds a person to a group (POST
// /api/v3/groups/{id}/members). The account must exist and not be deactivated.
type AddMemberUsecase struct{ deps MembershipDeps }

func NewAddMemberUsecase(deps MembershipDeps) *AddMemberUsecase {
	return &AddMemberUsecase{deps: withNow(deps)}
}

func (u *AddMemberUsecase) Run(ctx context.Context, in MembershipInput) (_ MembershipOutput, err error) {
	defer derrors.Wrap(&err, "group.AddMemberUsecase.Run")
	return changeMembership(ctx, u.deps, in, actionAddMember, ErrAccountNotFound,
		func(group *domain.Group, by, account domain.AccountID, now time.Time) error {
			if err := mustBeActive(ctx, u.deps.AccountStatusPort, account); err != nil {
				return err
			}
			return group.AddMember(by, account, now)
		})
}
