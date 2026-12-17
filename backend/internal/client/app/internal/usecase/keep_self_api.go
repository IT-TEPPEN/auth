package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// KeepSelfAPIUsecase registers the auth app's own API at startup, or brings it in line with
// ISSUER_URL and the code (ADR-025 §4). Every server runs it; the audit log shows the system as the
// actor.
type KeepSelfAPIUsecase struct{ deps KeepSelfAPIDeps }

type KeepSelfAPIDeps struct {
	APIRepository domain.APIRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type KeepSelfAPIInput struct {
	IssuerURL string // ISSUER_URL, not empty
	// Schemes is domain.HTTPOrHTTPS in development, else domain.HTTPSOnly.
	Schemes domain.Schemes
}

func NewKeepSelfAPIUsecase(deps KeepSelfAPIDeps) *KeepSelfAPIUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &KeepSelfAPIUsecase{deps: deps}
}

func (u *KeepSelfAPIUsecase) Run(ctx context.Context, in KeepSelfAPIInput) (err error) {
	defer derrors.Wrap(&err, "client.KeepSelfAPIUsecase.Run")
	identifier, err := domain.APIIdentifier(in.IssuerURL, domain.SelfAPIID, in.Schemes)
	if err != nil {
		return err
	}
	now := u.deps.Now()
	keep := func(api *domain.API) error { return api.KeepSelf(identifier, now) }
	err = u.deps.APIRepository.Update(ctx, domain.SelfAPIID, keep)
	if !errors.Is(err, domain.ErrAPINotFound) {
		return err
	}
	api, err := domain.NewSelfAPI(identifier, now)
	if err != nil {
		return err
	}
	err = u.deps.APIRepository.Create(ctx, api)
	if errors.Is(err, domain.ErrDuplicateAPIID) {
		// Another server registered it meanwhile.
		return u.deps.APIRepository.Update(ctx, domain.SelfAPIID, keep)
	}
	return err
}
