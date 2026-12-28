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

// ChangeSystemUserUsecase: an admin or a manager renames a system user that is not deleted, stops it
// or lets it run again, or replaces its scopes, based on the version they read
// (PATCH /api/v3/system-users/{id}). A change that leaves everything as it was records nothing.
type ChangeSystemUserUsecase struct{ deps ChangeSystemUserDeps }

type ChangeSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	APIPort              port.APIPort
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type ChangeSystemUserInput struct {
	Actor        principal.Principal
	SystemUserID string
	Version      int64         // the version the change is based on
	Name         *string       // nil keeps the name
	Active       *bool         // nil keeps it as it is
	Scopes       *[]ScopeInput // nil keeps them; otherwise they replace all the scopes
}

type ScopeInput struct {
	APIID string
	Scope string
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
	change := domain.Change{Name: name, Active: input.Active}
	var assignable []domain.Scope
	if input.Scopes != nil {
		scopes := make([]domain.Scope, len(*input.Scopes))
		for i, in := range *input.Scopes {
			if scopes[i], err = domain.NewScope(in.APIID, in.Scope); err != nil {
				return ChangeSystemUserOutput{}, domain.ErrScopeNotAssignable
			}
		}
		change.Scopes = &scopes
		if assignable, err = u.assignable(ctx, id); err != nil {
			return ChangeSystemUserOutput{}, err
		}
	}

	var systemUser *domain.SystemUser
	err = u.deps.SystemUserRepository.Update(ctx, id, func(_ context.Context, found *domain.SystemUser) error {
		systemUser = found
		if systemUser.IsDeleted() {
			return ErrNotFound
		}
		by, allowed := changerOf(input.Actor, systemUser)
		if !allowed {
			return audit.DenyWith(ErrNotAllowedUpdate, actionUpdate, systemUserTarget(input.SystemUserID), nil)
		}
		return systemUser.Change(by, input.Version, change, assignable, u.deps.Now())
	})
	if err != nil {
		return ChangeSystemUserOutput{}, err
	}
	return ChangeSystemUserOutput{SystemUser: systemUser}, nil
}

// assignable reads the scopes the system user's app may use for system users, before the change: the
// app of a system user never changes.
func (u *ChangeSystemUserUsecase) assignable(ctx context.Context, id domain.ID) ([]domain.Scope, error) {
	systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	if systemUser == nil {
		return nil, ErrNotFound
	}
	scopes, err := u.deps.APIPort.ScopesForSystemUsers(ctx, systemUser.App().String())
	if err != nil {
		return nil, err
	}
	return toScopes(scopes), nil
}
