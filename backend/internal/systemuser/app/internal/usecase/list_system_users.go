package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// ListSystemUsersUsecase: anyone signed in lists the system users (GET /api/v3/system-users).
type ListSystemUsersUsecase struct{ deps ListSystemUsersDeps }

type ListSystemUsersDeps struct {
	SystemUserRepository domain.SystemUserRepository
}

// ListSystemUsersInput is the filter. An app ID that is empty matches nothing.
type ListSystemUsersInput struct {
	AppID   *string
	Active  domain.TriState
	Deleted domain.TriState
}

type ListSystemUsersOutput struct {
	SystemUsers []*domain.SystemUser // oldest first
}

func NewListSystemUsersUsecase(deps ListSystemUsersDeps) *ListSystemUsersUsecase {
	return &ListSystemUsersUsecase{deps: deps}
}

func (u *ListSystemUsersUsecase) Run(ctx context.Context, input ListSystemUsersInput) (_ ListSystemUsersOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.ListSystemUsersUsecase.Run")
	filter := domain.Filter{Active: input.Active, Deleted: input.Deleted}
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
	return ListSystemUsersOutput{SystemUsers: systemUsers}, nil
}
