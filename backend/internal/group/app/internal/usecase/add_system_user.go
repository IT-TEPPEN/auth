package usecase

import (
	"context"
	"slices"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// AddSystemUserUsecase: someone who manages both the group and the system user, or an
// administrator, puts the system user in the group (POST /api/v3/groups/{id}/system-users,
// ADR-022 §4). A system user is in one group at most.
type AddSystemUserUsecase struct{ deps SystemUsersDeps }

func NewAddSystemUserUsecase(deps SystemUsersDeps) *AddSystemUserUsecase {
	return &AddSystemUserUsecase{deps: systemUsersWithNow(deps)}
}

func (u *AddSystemUserUsecase) Run(ctx context.Context, in SystemUsersInput) (_ SystemUsersOutput, err error) {
	defer derrors.Wrap(&err, "group.AddSystemUserUsecase.Run")
	details := map[string]any{"system_user_id": in.SystemUserID}
	group, err := manage(ctx, u.deps.GroupRepository, in.Actor, in.GroupID, actionAddSystemUser, details,
		func(group *domain.Group, by domain.AccountID) error {
			// The system user is looked up only after the group's permission check, so that someone
			// who may not change the group learns nothing about system users.
			id, err := domain.NewSystemUserID(in.SystemUserID)
			if err != nil {
				return ErrSystemUserNotFound
			}
			managers, found, err := u.deps.SystemUserPort.ManagersOf(ctx, id.String())
			if err != nil {
				return err
			}
			if !found {
				return ErrSystemUserNotFound
			}
			if !in.Actor.IsAdmin() && !slices.Contains(managers, by.Int64()) {
				return audit.DenyWith(ErrNotAllowedAddSystemUser, actionAddSystemUser, groupTarget(group.ID()), details)
			}
			return group.AddSystemUser(by, id, u.deps.Now())
		})
	return SystemUsersOutput{Group: group}, err
}
