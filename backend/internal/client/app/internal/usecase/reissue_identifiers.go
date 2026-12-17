package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ReissueIdentifiersUsecase gives the apps' APIs the identifiers of the current ISSUER_URL at
// startup (ADR-026 §6). Every server runs it; the audit log shows the system as the actor. The auth
// app's own API is KeepSelfAPIUsecase's.
type ReissueIdentifiersUsecase struct{ deps ReissueIdentifiersDeps }

type ReissueIdentifiersDeps struct {
	APIRepository domain.APIRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ReissueIdentifiersInput struct {
	IssuerURL string // ISSUER_URL, not empty
	// Schemes is domain.HTTPOrHTTPS where http URLs are allowed, else domain.HTTPSOnly.
	Schemes domain.Schemes
}

func NewReissueIdentifiersUsecase(deps ReissueIdentifiersDeps) *ReissueIdentifiersUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ReissueIdentifiersUsecase{deps: deps}
}

// Run tries every API, so that one failure does not keep the others on the old identifier.
func (u *ReissueIdentifiersUsecase) Run(ctx context.Context, in ReissueIdentifiersInput) (err error) {
	defer derrors.Wrap(&err, "client.ReissueIdentifiersUsecase.Run")
	apis, err := u.deps.APIRepository.List(ctx)
	if err != nil {
		return err
	}
	now := u.deps.Now()
	var errs []error
	for _, api := range apis {
		if api.IsSelf() {
			continue
		}
		identifier, err := domain.APIIdentifier(in.IssuerURL, api.ID(), in.Schemes)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		reissue := func(api *domain.API) error { return api.Reissue(identifier, now) }
		if err := u.deps.APIRepository.Update(ctx, api.ID(), reissue); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
