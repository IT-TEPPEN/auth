package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// ChangeSystemUserUsecase: an admin or a manager renames a system user that is not deleted, or stops
// it or lets it run again, based on the version they read (PATCH /api/v3/system-users/{id}). A change
// that leaves everything as it was records nothing.
type ChangeSystemUserUsecase struct{ deps ChangeSystemUserDeps }

type ChangeSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type ChangeSystemUserInput struct {
	Actor        principal.Principal
	SystemUserID string
	Version      int64   // the version the change is based on
	Name         *string // nil keeps the name
	Active       *bool   // nil keeps it as it is
}

type ChangeSystemUserOutput struct {
	SystemUser *domain.SystemUser
}

func NewChangeSystemUserUsecase(deps ChangeSystemUserDeps) *ChangeSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &ChangeSystemUserUsecase{deps: deps}
}

func (u *ChangeSystemUserUsecase) Run(ctx context.Context, input ChangeSystemUserInput) (_ ChangeSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.ChangeSystemUserUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return ChangeSystemUserOutput{}, ErrNotFound
	}
	var name *domain.Name
	if input.Name != nil {
		n, err := domain.NewName(*input.Name)
		if err != nil {
			return ChangeSystemUserOutput{}, err
		}
		name = &n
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
		return systemUser.Change(by, input.Version, name, input.Active, u.deps.Now())
	})
	if err != nil {
		return ChangeSystemUserOutput{}, err
	}
	return ChangeSystemUserOutput{SystemUser: systemUser}, nil
}
