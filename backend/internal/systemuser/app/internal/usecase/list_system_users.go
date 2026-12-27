package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// ListSystemUsersUsecase: a signed-in user lists the system users they may read
// (GET /api/v3/system-users): an admin every one, others those they manage and those of the apps they own.
type ListSystemUsersUsecase struct{ deps ListSystemUsersDeps }

type ListSystemUsersDeps struct {
	SystemUserRepository domain.SystemUserRepository
	AppPort              port.AppPort
}

// ListSystemUsersInput is the filter. An app ID that is empty matches nothing. Active and Deleted
// are true, false or all.
type ListSystemUsersInput struct {
	Actor   principal.Principal
	AppID   *string
	Active  string
	Deleted string
}

type ListSystemUsersOutput struct {
	SystemUsers []*domain.SystemUser // oldest first
}

func NewListSystemUsersUsecase(deps ListSystemUsersDeps) *ListSystemUsersUsecase {
	return &ListSystemUsersUsecase{deps: deps}
}

func (u *ListSystemUsersUsecase) Run(ctx context.Context, input ListSystemUsersInput) (_ ListSystemUsersOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.ListSystemUsersUsecase.Run")
	active, err := domain.ParseTriState(input.Active)
	if err != nil {
		return ListSystemUsersOutput{}, err
	}
	deleted, err := domain.ParseTriState(input.Deleted)
	if err != nil {
		return ListSystemUsersOutput{}, err
	}
	filter := domain.Filter{Active: active, Deleted: deleted}
	if input.AppID != nil {
		app, err := domain.NewAppID(*input.AppID)
		if err != nil {
			return ListSystemUsersOutput{}, nil
		}
		filter.App = &app
	}
	systemUsers, err := u.deps.SystemUserRepository.List(ctx, filter)
	if err != nil {
		return ListSystemUsersOutput{}, err
	}
	readable := make([]*domain.SystemUser, 0, len(systemUsers))
	apps := map[domain.AppID]port.App{}
	for _, systemUser := range systemUsers {
		// Admins and managers read without the app; the app is read once, for its owners.
		app, ok := apps[systemUser.App()]
		if _, changer := changerOf(input.Actor, systemUser); !ok && !changer {
			if app, _, err = u.deps.AppPort.Find(ctx, systemUser.App().String()); err != nil {
				return ListSystemUsersOutput{}, err
			}
			apps[systemUser.App()] = app
		}
		if mayRead(input.Actor, systemUser, app) {
			readable = append(readable, systemUser)
		}
	}
	return ListSystemUsersOutput{SystemUsers: readable}, nil
}
