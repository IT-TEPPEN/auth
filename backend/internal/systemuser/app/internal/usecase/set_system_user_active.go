package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// SetSystemUserActiveUsecase: the account context stops the system users that a user it deactivates
// alone managed (ADR-013 6), whatever their version. Repeating it changes nothing and records nothing.
type SetSystemUserActiveUsecase struct{ deps SetSystemUserActiveDeps }

type SetSystemUserActiveDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type SetSystemUserActiveInput struct {
	Actor        principal.Principal
	SystemUserID string
	Active       bool
}

type SetSystemUserActiveOutput struct {
	SystemUser *domain.SystemUser
}

func NewSetSystemUserActiveUsecase(deps SetSystemUserActiveDeps) *SetSystemUserActiveUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &SetSystemUserActiveUsecase{deps: deps}
}

func (u *SetSystemUserActiveUsecase) Run(ctx context.Context, input SetSystemUserActiveInput) (_ SetSystemUserActiveOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.SetSystemUserActiveUsecase.Run")
	action := actionDeactivate
	if input.Active {
		action = actionReactivate
	}
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return SetSystemUserActiveOutput{}, ErrNotFound
	}

	var systemUser *domain.SystemUser
	err = u.deps.SystemUserRepository.Update(ctx, id, func(_ context.Context, found *domain.SystemUser) error {
		systemUser = found
		if systemUser.IsDeleted() {
			return ErrNotFound
		}
		by, allowed := changerOf(input.Actor, systemUser)
		if !allowed {
			return audit.DenyWith(ErrNotAllowedUpdate, action, systemUserTarget(input.SystemUserID), nil)
		}
		return systemUser.SetActive(by, input.Active, u.deps.Now())
	})
	if err != nil {
		return SetSystemUserActiveOutput{}, err
	}
	return SetSystemUserActiveOutput{SystemUser: systemUser}, nil
}
