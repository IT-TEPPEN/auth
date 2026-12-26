package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// GetSystemUserUsecase: an admin, a manager or an owner of the app reads a system user
// (GET /api/v3/system-users/{id}). Deleted system users are returned too.
type GetSystemUserUsecase struct{ deps GetSystemUserDeps }

type GetSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	AppPort              port.AppPort
}

type GetSystemUserInput struct {
	Actor        principal.Principal
	SystemUserID string
}

type GetSystemUserOutput struct {
	SystemUser *domain.SystemUser
}

func NewGetSystemUserUsecase(deps GetSystemUserDeps) *GetSystemUserUsecase {
	return &GetSystemUserUsecase{deps: deps}
}

func (u *GetSystemUserUsecase) Run(ctx context.Context, input GetSystemUserInput) (_ GetSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.GetSystemUserUsecase.Run")
	systemUser, err := readable(ctx, u.deps.SystemUserRepository, u.deps.AppPort, input.Actor, input.SystemUserID)
	if err != nil {
		return GetSystemUserOutput{}, err
	}
	return GetSystemUserOutput{SystemUser: systemUser}, nil
}

// readable finds the system user if the actor may read it. A refusal is recorded as system_users:read.
func readable(ctx context.Context, systemUsers domain.SystemUserRepository, apps port.AppPort, actor principal.Principal, systemUserID string) (*domain.SystemUser, error) {
	id, err := domain.NewID(systemUserID)
	if err != nil {
		return nil, ErrNotFound
	}
	systemUser, err := systemUsers.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	if systemUser == nil {
		return nil, ErrNotFound
	}
	app, _, err := apps.Find(ctx, systemUser.App().String())
	if err != nil {
		return nil, err
	}
	if !mayRead(actor, systemUser, app) {
		return nil, audit.Deny(ErrNotAllowedRead, actionRead, systemUserTarget(systemUserID))
	}
	return systemUser, nil
}
