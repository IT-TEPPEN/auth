package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// CreateSystemUserUsecase: anyone signed in creates a system user and becomes its owner
// (POST /api/v2/system-users).
type CreateSystemUserUsecase struct{ deps CreateSystemUserDeps }

type CreateSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type CreateSystemUserInput struct {
	Actor           principal.Principal
	Name            string
	ApplicationURLs []string
}

type CreateSystemUserOutput struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey // none yet
}

func NewCreateSystemUserUsecase(deps CreateSystemUserDeps) *CreateSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &CreateSystemUserUsecase{deps: deps}
}

func (u *CreateSystemUserUsecase) Run(ctx context.Context, input CreateSystemUserInput) (_ CreateSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.CreateSystemUserUsecase.Run")
	name, err := domain.NewName(input.Name)
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	applicationURLs, err := domain.NewApplicationURLs(input.ApplicationURLs)
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	owner, err := domain.NewAccountID(input.Actor.AccountID())
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	id, err := u.deps.SystemUserRepository.NextID(ctx)
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	systemUser, err := domain.NewSystemUser(id, name, owner, applicationURLs, u.deps.Now())
	if err != nil {
		return CreateSystemUserOutput{}, err
	}

	if err := u.deps.SystemUserRepository.Create(ctx, systemUser); err != nil {
		return CreateSystemUserOutput{}, err
	}
	return CreateSystemUserOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
