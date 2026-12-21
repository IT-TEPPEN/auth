package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
)

// FindAppNamesUsecase: the names of the apps that system users belong to, for those who read a system
// user but may not read its app (ADR-026: only owners and administrators read an app).
type FindAppNamesUsecase struct{ deps FindAppNamesDeps }

type FindAppNamesDeps struct {
	AppPort port.AppPort
}

type FindAppNamesInput struct {
	AppIDs []string
}

type FindAppNamesOutput struct {
	Names map[string]string // by app ID; an app that is not found has none
}

func NewFindAppNamesUsecase(deps FindAppNamesDeps) *FindAppNamesUsecase {
	return &FindAppNamesUsecase{deps: deps}
}

func (u *FindAppNamesUsecase) Run(ctx context.Context, input FindAppNamesInput) (_ FindAppNamesOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.FindAppNamesUsecase.Run")
	names := make(map[string]string)
	for _, id := range input.AppIDs {
		if _, done := names[id]; done {
			continue
		}
		app, found, err := u.deps.AppPort.Find(ctx, id)
		if err != nil {
			return FindAppNamesOutput{}, err
		}
		if found {
			names[id] = app.Name
		}
	}
	return FindAppNamesOutput{Names: names}, nil
}
