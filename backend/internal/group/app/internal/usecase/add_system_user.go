package usecase

import (
	"context"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// AddSystemUserUsecase: someone who manages both the group and the system user, or an
// administrator, puts the system user in the group (POST /api/v3/groups/{id}/system-users,
// ADR-022 §4). A system user is in one group at most.
type AddSystemUserUsecase struct{ deps AddSystemUserDeps }

type AddSystemUserDeps struct {
	GroupRepository domain.GroupRepository
	SystemUserPort  port.SystemUserPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type AddSystemUserInput struct {
	Actor        principal.Principal
	GroupID      string // from the path
	SystemUserID string
}

type AddSystemUserOutput struct {
	Group *domain.Group // after the change
}

func NewAddSystemUserUsecase(deps AddSystemUserDeps) *AddSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &AddSystemUserUsecase{deps: deps}
}

func (u *AddSystemUserUsecase) Run(ctx context.Context, in AddSystemUserInput) (_ AddSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "group.AddSystemUserUsecase.Run")
	id, by, err := changeTarget(in.Actor, in.GroupID)
	if err != nil {
		return AddSystemUserOutput{}, err
	}
	details := map[string]any{"system_user_id": in.SystemUserID}
	var changed *domain.Group
	err = u.deps.GroupRepository.Update(ctx, id, func(ctx context.Context, group *domain.Group) error {
		if !canManage(in.Actor, group) {
			return audit.DenyWith(ErrNotAllowedChangeGroup, actionAddSystemUser, groupTarget(id), details)
		}
		changed = group
		// The system user is looked up only after the group's permission check, so that someone who
		// may not change the group learns nothing about system users.
		systemUser, err := domain.NewSystemUserID(in.SystemUserID)
		if err != nil {
			return ErrSystemUserNotFound
		}
		managers, found, err := u.deps.SystemUserPort.ManagersOf(ctx, systemUser.String())
		if err != nil {
			return err
		}
		if !found {
			return ErrSystemUserNotFound
		}
		if !in.Actor.IsAdmin() && !slices.Contains(managers, by.Int64()) {
			return audit.DenyWith(ErrNotAllowedAddSystemUser, actionAddSystemUser, groupTarget(id), details)
		}
		return group.AddSystemUser(by, systemUser, u.deps.Now())
	})
	if err != nil {
		return AddSystemUserOutput{}, err
	}
	return AddSystemUserOutput{Group: changed}, nil
}
