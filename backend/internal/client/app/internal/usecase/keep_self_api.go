package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// KeepSelfAPIUsecase registers the auth app's own API at startup, or brings it in line with the code
// (ADR-025 §4). Every server runs it; the audit log shows the system as the
// actor.
type KeepSelfAPIUsecase struct{ deps KeepSelfAPIDeps }

type KeepSelfAPIDeps struct {
	APIRepository domain.APIRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

func NewKeepSelfAPIUsecase(deps KeepSelfAPIDeps) *KeepSelfAPIUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &KeepSelfAPIUsecase{deps: deps}
}

func (u *KeepSelfAPIUsecase) Run(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "client.KeepSelfAPIUsecase.Run")
	now := u.deps.Now()
	keep := func(_ context.Context, api *domain.API) error { return api.KeepSelf(now) }
	err = u.deps.APIRepository.Update(ctx, domain.SelfAPIID, keep)
	if !errors.Is(err, domain.ErrAPINotFound) {
		return err
	}
	err = u.deps.APIRepository.Create(ctx, domain.NewSelfAPI(now))
	if errors.Is(err, domain.ErrDuplicateAPIID) {
		// Another server registered it meanwhile.
		return u.deps.APIRepository.Update(ctx, domain.SelfAPIID, keep)
	}
	return err
}
