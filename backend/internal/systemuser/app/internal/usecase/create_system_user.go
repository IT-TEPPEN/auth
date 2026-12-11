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

// CreateSystemUserUsecase: anyone signed in creates a system user and becomes its owner
// (POST /api/v2/system-users). It checks the input before the name's uniqueness, as the Python
// version does.
type CreateSystemUserUsecase struct{ deps CreateSystemUserDeps }

type CreateSystemUserDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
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
	var systemUser *domain.SystemUser
	err = u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		id, err := u.deps.SystemUserRepository.NextID(ctx)
		if err != nil {
			return err
		}
		taken, err := u.deps.SystemUserRepository.NameTaken(ctx, name, id)
		if err != nil {
			return err
		}
		if taken {
			return domain.ErrDuplicateName
		}
		if systemUser, err = domain.NewSystemUser(id, name, owner, applicationURLs, u.deps.Now()); err != nil {
			return err
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionCreate, Target: systemUserTarget(id.String()), Result: audit.Success,
			Details: map[string]any{"name": name.String(), "application_urls": urlStrings(systemUser)},
		})
	})
	if err != nil {
		return CreateSystemUserOutput{}, err
	}
	return CreateSystemUserOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
