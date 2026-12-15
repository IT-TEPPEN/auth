package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// AddManagerUsecase: a manager or an administrator makes a person a manager of a group, and a
// member if they are not one (POST /api/v3/groups/{id}/managers). The account must exist and not be
// deactivated.
type AddManagerUsecase struct{ deps MembershipDeps }

func NewAddManagerUsecase(deps MembershipDeps) *AddManagerUsecase {
	return &AddManagerUsecase{deps: withNow(deps)}
}

func (u *AddManagerUsecase) Run(ctx context.Context, in MembershipInput) (_ MembershipOutput, err error) {
	defer derrors.Wrap(&err, "group.AddManagerUsecase.Run")
	return changeMembership(ctx, u.deps, in, actionAddManager, ErrAccountNotFound,
		func(group *domain.Group, by, account domain.AccountID, now time.Time) error {
			if err := mustBeActive(ctx, u.deps.AccountStatusPort, account); err != nil {
				return err
			}
			return group.AddManager(by, account, now)
		})
}
