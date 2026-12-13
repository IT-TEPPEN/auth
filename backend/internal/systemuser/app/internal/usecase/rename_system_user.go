package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RenameSystemUserUsecase: an admin or a manager renames a system user that is not deleted
// (PATCH /api/v2/system-users/{id}). Renaming to the same name records nothing.
type RenameSystemUserUsecase struct{ deps RenameSystemUserDeps }

type RenameSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type RenameSystemUserInput struct {
	Actor        principal.Principal
	SystemUserID string
	Name         string
}

type RenameSystemUserOutput struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey // not expired
}

func NewRenameSystemUserUsecase(deps RenameSystemUserDeps) *RenameSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &RenameSystemUserUsecase{deps: deps}
}

func (u *RenameSystemUserUsecase) Run(ctx context.Context, input RenameSystemUserInput) (_ RenameSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.RenameSystemUserUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return RenameSystemUserOutput{}, ErrNotFound
	}
	name, err := domain.NewName(input.Name)
	if err != nil {
		return RenameSystemUserOutput{}, err
	}

	var systemUser *domain.SystemUser
	err = u.deps.SystemUserRepository.Update(ctx, id, func(found *domain.SystemUser) error {
		systemUser = found
		if systemUser.IsDeleted() {
			return ErrNotFound
		}
		by, allowed := changerOf(input.Actor, systemUser)
		if !allowed {
			return audit.DenyWith(ErrNotAllowedUpdate, actionUpdate, systemUserTarget(input.SystemUserID), nil)
		}
		return systemUser.Rename(by, name, u.deps.Now())
	})
	if err != nil {
		return RenameSystemUserOutput{}, err
	}
	return RenameSystemUserOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
