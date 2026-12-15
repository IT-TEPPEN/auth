package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ListAppsUsecase: a person lists the apps they own; an administrator lists every app, to restore
// those left without an owner (GET /api/v3/apps).
type ListAppsUsecase struct{ deps ListAppsDeps }

type ListAppsDeps struct {
	AppRepository domain.AppRepository
}

type ListAppsInput struct {
	Actor principal.Principal
}

type ListAppsOutput struct {
	Apps []*domain.App // oldest first
}

func NewListAppsUsecase(deps ListAppsDeps) *ListAppsUsecase { return &ListAppsUsecase{deps: deps} }

func (u *ListAppsUsecase) Run(ctx context.Context, in ListAppsInput) (_ ListAppsOutput, err error) {
	defer derrors.Wrap(&err, "client.ListAppsUsecase.Run")
	if in.Actor.IsAdmin() {
		apps, err := u.deps.AppRepository.List(ctx)
		return ListAppsOutput{Apps: apps}, err
	}
	account, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ListAppsOutput{}, err
	}
	apps, err := u.deps.AppRepository.ListOwnedBy(ctx, account)
	return ListAppsOutput{Apps: apps}, err
}
