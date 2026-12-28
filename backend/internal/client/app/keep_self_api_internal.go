package app

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// KeepSelfAPIInternalUsecase registers one of the auth app's own APIs at startup, or brings it in line with
// the code (ADR-025 §4). Every server runs it; the audit log shows the system as the actor.
type KeepSelfAPIInternalUsecase struct{ deps KeepSelfAPIInternalDeps }

type KeepSelfAPIInternalDeps struct {
	APIRepository domain.APIRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewKeepSelfAPIInternalUsecase(deps KeepSelfAPIInternalDeps) *KeepSelfAPIInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &KeepSelfAPIInternalUsecase{deps: deps}
}

type KeepSelfAPIInternalInput struct {
	APIID string
}

func (u *KeepSelfAPIInternalUsecase) Run(ctx context.Context, input KeepSelfAPIInternalInput) (err error) {
	defer derrors.Wrap(&err, "client.KeepSelfAPIInternalUsecase.Run")
	id, err := domain.NewAPIID(input.APIID)
	if err != nil {
		return err
	}
	now := u.deps.Now()
	api, err := domain.NewSelfAPI(id, now)
	if err != nil {
		return err
	}
	keep := func(_ context.Context, api *domain.API) error { return api.KeepSelf(now) }
	err = u.deps.APIRepository.Update(ctx, id, keep)
	if !errors.Is(err, domain.ErrAPINotFound) {
		return err
	}
	err = u.deps.APIRepository.Create(ctx, api)
	if errors.Is(err, domain.ErrDuplicateAPIID) {
		// Another server registered it meanwhile.
		return u.deps.APIRepository.Update(ctx, id, keep)
	}
	return err
}
