package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindAppInternalUsecase: another context reads an app, its owners and its approval (the systemuser
// context before an owner creates a system user, ADR-026 §8).
type FindAppInternalUsecase struct{ deps FindAppInternalDeps }

type FindAppInternalDeps struct {
	AppRepository domain.AppRepository
}

type FindAppInternalInput struct {
	AppID string
}

type FindAppInternalOutput struct {
	App *domain.App // nil if there is no such app
}

func NewFindAppInternalUsecase(deps FindAppInternalDeps) *FindAppInternalUsecase {
	return &FindAppInternalUsecase{deps: deps}
}

func (u *FindAppInternalUsecase) Run(ctx context.Context, in FindAppInternalInput) (_ FindAppInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.FindAppInternalUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return FindAppInternalOutput{}, nil
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil {
		return FindAppInternalOutput{}, err
	}
	return FindAppInternalOutput{App: app}, nil
}
