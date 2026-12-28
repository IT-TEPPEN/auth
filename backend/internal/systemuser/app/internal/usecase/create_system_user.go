package usecase

import (
	"context"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// CreateSystemUserUsecase: an owner of an approved app creates a system user of the app and becomes
// its first manager (POST /api/v3/system-users, ADR-026 §8).
type CreateSystemUserUsecase struct{ deps CreateSystemUserDeps }

type CreateSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	AppPort              port.AppPort
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type CreateSystemUserInput struct {
	Actor principal.Principal
	AppID string
	Name  string
}

type CreateSystemUserOutput struct {
	SystemUser *domain.SystemUser
}

func NewCreateSystemUserUsecase(deps CreateSystemUserDeps) *CreateSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &CreateSystemUserUsecase{deps: deps}
}

func (u *CreateSystemUserUsecase) Run(ctx context.Context, input CreateSystemUserInput) (_ CreateSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.CreateSystemUserUsecase.Run")
	appID, err := domain.NewAppID(input.AppID)
	if err != nil {
		return CreateSystemUserOutput{}, validation.NewError("app_id", validation.Violation{Kind: validation.KindMissing})
	}
	name, err := domain.NewName(input.Name)
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	app, found, err := u.deps.AppPort.Find(ctx, appID.String())
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	if !found {
		return CreateSystemUserOutput{}, ErrAppNotFound
	}
	owner, err := domain.NewAccountID(input.Actor.AccountID())
	if err != nil || !input.Actor.IsUser() || !slices.Contains(app.Owners, owner.Int64()) {
		return CreateSystemUserOutput{}, audit.DenyWith(ErrNotAllowedCreate, actionCreate, nil, map[string]any{"app_id": appID.String()})
	}
	if !app.Approved {
		return CreateSystemUserOutput{}, ErrAppNotApproved
	}
	id, err := u.deps.SystemUserRepository.NextID(ctx)
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	systemUser, err := domain.NewSystemUser(id, appID, name, owner, u.deps.Now())
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	if err := u.deps.SystemUserRepository.Create(ctx, systemUser); err != nil {
		return CreateSystemUserOutput{}, err
	}
	return CreateSystemUserOutput{SystemUser: systemUser}, nil
}
