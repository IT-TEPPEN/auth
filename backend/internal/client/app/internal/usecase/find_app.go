package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindAppUsecase: another context reads an app, its owners and its approval (the systemuser context
// before an owner creates a system user, ADR-026 §8). It checks no permission: the caller does.
type FindAppUsecase struct{ deps FindAppDeps }

type FindAppDeps struct {
	AppRepository domain.AppRepository
}

type FindAppInput struct {
	AppID string
}

type FindAppOutput struct {
	App *domain.App // nil if there is no such app
}

func NewFindAppUsecase(deps FindAppDeps) *FindAppUsecase { return &FindAppUsecase{deps: deps} }

func (u *FindAppUsecase) Run(ctx context.Context, in FindAppInput) (_ FindAppOutput, err error) {
	defer derrors.Wrap(&err, "client.FindAppUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return FindAppOutput{}, nil
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil {
		return FindAppOutput{}, err
	}
	return FindAppOutput{App: app}, nil
}
