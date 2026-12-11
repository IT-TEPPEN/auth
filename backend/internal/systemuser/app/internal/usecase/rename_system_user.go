package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RenameSystemUserUsecase: an admin or a manager renames a system user that is not deleted
// (PATCH /api/v2/system-users/{id}). Renaming to the same name records nothing.
type RenameSystemUserUsecase struct{ deps RenameSystemUserDeps }

type RenameSystemUserDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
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

// Run checks the permission before the input, so that someone who may not change the system user
// learns nothing from the validation errors.
func (u *RenameSystemUserUsecase) Run(ctx context.Context, input RenameSystemUserInput) (_ RenameSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.RenameSystemUserUsecase.Run")
	var systemUser *domain.SystemUser
	err = u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		id, err := domain.NewID(input.SystemUserID)
		if err != nil {
			return ErrNotFound
		}
		// Find locks the system user until the transaction ends.
		systemUser, err = u.deps.SystemUserRepository.Find(ctx, id)
		if err != nil {
			return err
		}
		if systemUser == nil || systemUser.IsDeleted() {
			return ErrNotFound
		}
		if !mayChange(input.Actor, systemUser) {
			return audit.DenyWith(ErrNotAllowedUpdate, actionUpdate, systemUserTarget(input.SystemUserID), nil)
		}

		name, err := domain.NewName(input.Name)
		if err != nil {
			return err
		}
		taken, err := u.deps.SystemUserRepository.NameTaken(ctx, name, systemUser.ID())
		if err != nil {
			return err
		}
		if taken {
			return domain.ErrDuplicateName
		}
		before := systemUser.Name().String()
		if err := systemUser.Rename(name, u.deps.Now()); err != nil {
			return err
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}

		after := systemUser.Name().String()
		if before == after {
			return nil
		}
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionUpdate, Target: systemUserTarget(input.SystemUserID), Result: audit.Success,
			Details: map[string]any{"before": map[string]any{"name": before}, "after": map[string]any{"name": after}},
		})
	})
	if err != nil {
		return RenameSystemUserOutput{}, err
	}
	return RenameSystemUserOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
