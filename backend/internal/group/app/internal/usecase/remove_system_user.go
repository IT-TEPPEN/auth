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

// RemoveSystemUserUsecase: a manager of the group, a manager of the system user, or an
// administrator, takes the system user out of the group (DELETE
// /api/v3/groups/{id}/system-users/{system_user_id}). Taking it out only narrows what it can use.
type RemoveSystemUserUsecase struct{ deps RemoveSystemUserDeps }

type RemoveSystemUserDeps struct {
	GroupRepository domain.GroupRepository
	SystemUserPort  port.SystemUserPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RemoveSystemUserInput struct {
	Actor        principal.Principal
	GroupID      string // from the path
	SystemUserID string
}

type RemoveSystemUserOutput struct {
	// Group is the group after the change, or nil for a manager of the system user who may not read
	// the group: taking the system user out does not show them who is in it.
	Group *domain.Group
}

func NewRemoveSystemUserUsecase(deps RemoveSystemUserDeps) *RemoveSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RemoveSystemUserUsecase{deps: deps}
}

func (u *RemoveSystemUserUsecase) Run(ctx context.Context, in RemoveSystemUserInput) (_ RemoveSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "group.RemoveSystemUserUsecase.Run")
	id, by, err := changeTarget(in.Actor, in.GroupID)
	if err != nil {
		return RemoveSystemUserOutput{}, err
	}
	details := map[string]any{"system_user_id": in.SystemUserID}
	var changed *domain.Group
	err = u.deps.GroupRepository.Update(ctx, id, func(ctx context.Context, group *domain.Group) error {
		if !canManage(in.Actor, group) {
			managers, _, err := u.deps.SystemUserPort.ManagersOf(ctx, in.SystemUserID)
			if err != nil {
				return err
			}
			if !slices.Contains(managers, by.Int64()) {
				return audit.DenyWith(ErrNotAllowedChangeGroup, actionRemoveSystemUser, groupTarget(id), details)
			}
		}
		if canRead(in.Actor, group) {
			changed = group
		}
		systemUser, err := domain.NewSystemUserID(in.SystemUserID)
		if err != nil {
			return domain.ErrSystemUserNotInGroup
		}
		return group.RemoveSystemUser(by, systemUser, u.deps.Now())
	})
	if err != nil {
		return RemoveSystemUserOutput{}, err
	}
	return RemoveSystemUserOutput{Group: changed}, nil
}
