package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// RemoveSystemUserUsecase: a manager of the group, or an administrator, takes a system user out of
// the group (DELETE /api/v3/groups/{id}/system-users/{system_user_id}).
type RemoveSystemUserUsecase struct{ deps SystemUsersDeps }

func NewRemoveSystemUserUsecase(deps SystemUsersDeps) *RemoveSystemUserUsecase {
	return &RemoveSystemUserUsecase{deps: systemUsersWithNow(deps)}
}

func (u *RemoveSystemUserUsecase) Run(ctx context.Context, in SystemUsersInput) (_ SystemUsersOutput, err error) {
	defer derrors.Wrap(&err, "group.RemoveSystemUserUsecase.Run")
	group, err := manage(ctx, u.deps.GroupRepository, in.Actor, in.GroupID, actionRemoveSystemUser,
		map[string]any{"system_user_id": in.SystemUserID},
		func(group *domain.Group, by domain.AccountID) error {
			id, err := domain.NewSystemUserID(in.SystemUserID)
			if err != nil {
				return domain.ErrSystemUserNotInGroup
			}
			return group.RemoveSystemUser(by, id, u.deps.Now())
		})
	return SystemUsersOutput{Group: group}, err
}
