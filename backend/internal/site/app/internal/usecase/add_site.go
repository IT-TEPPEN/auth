package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

// AddSiteUsecase: an admin registers a site (POST /api/sites). The permission is checked before
// the URL.
type AddSiteUsecase struct{ deps AddSiteDeps }

type AddSiteDeps struct {
	SiteRepository domain.SiteRepository
}

type AddSiteInput struct {
	Actor principal.Principal
	// URL nil is invalid.
	URL *string
}

type AddSiteOutput struct {
	Site *domain.Site
}

func NewAddSiteUsecase(deps AddSiteDeps) *AddSiteUsecase {
	return &AddSiteUsecase{deps: deps}
}

func (u *AddSiteUsecase) Run(ctx context.Context, input AddSiteInput) (_ AddSiteOutput, err error) {
	defer derrors.Wrap(&err, "site.AddSiteUsecase.Run")
	if !input.Actor.IsAdmin() {
		return AddSiteOutput{}, audit.Deny(ErrNotAllowedAdd, actionCreate, nil)
	}
	if input.URL == nil {
		return AddSiteOutput{}, domain.ErrInvalidURL
	}
	url, err := domain.NewURL(*input.URL)
	if err != nil {
		return AddSiteOutput{}, err
	}
	by, err := domain.NewAccountID(input.Actor.AccountID())
	if err != nil {
		return AddSiteOutput{}, err
	}
	id, err := u.deps.SiteRepository.NextID(ctx)
	if err != nil {
		return AddSiteOutput{}, err
	}
	site, err := domain.NewSite(id, url, by)
	if err != nil {
		return AddSiteOutput{}, err
	}
	if err := u.deps.SiteRepository.Create(ctx, site); err != nil {
		return AddSiteOutput{}, err
	}
	return AddSiteOutput{Site: site}, nil
}
