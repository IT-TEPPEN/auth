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

// RenameSystemUserUsecase: an admin or a manager renames a system user (PATCH /api/v2/system-users/{id}).
// Renaming to the same name records nothing.
type RenameSystemUserUsecase struct {
	deps    RenameSystemUserDeps
	changer systemUserChanger
}

type RenameSystemUserDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

type RenameSystemUserInput struct {
	Actor        principal.Principal
	SystemUserID string
	Name         string
}

type RenameSystemUserOutput struct {
	SystemUserDetail
}

func NewRenameSystemUserUsecase(deps RenameSystemUserDeps) *RenameSystemUserUsecase {
	deps.Now = nowOrDefault(deps.Now)
	return &RenameSystemUserUsecase{
		deps:    deps,
		changer: newSystemUserChanger(deps.TransactorPort, deps.AuditLogPort, deps.SystemUserRepository),
	}
}

func (u *RenameSystemUserUsecase) Run(ctx context.Context, input RenameSystemUserInput) (_ RenameSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.RenameSystemUserUsecase.Run")
	systemUser, err := u.changer.change(ctx, input.Actor, input.SystemUserID, updateOp(input.SystemUserID),
		func(ctx context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
			name, err := domain.NewName(input.Name)
			if err != nil {
				return nil, err
			}
			if err := checkNameFree(ctx, u.deps.SystemUserRepository, name, systemUser.ID()); err != nil {
				return nil, err
			}
			before := systemUser.Name().String()
			if err := systemUser.Rename(name, u.deps.Now()); err != nil {
				return nil, err
			}
			return changed(map[string]any{"name": before}, map[string]any{"name": systemUser.Name().String()}), nil
		})
	if err != nil {
		return RenameSystemUserOutput{}, err
	}
	return RenameSystemUserOutput{newSystemUserDetail(systemUser, u.deps.Now())}, nil
}
