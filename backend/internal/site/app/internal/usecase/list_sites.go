package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

type ListSitesUsecase struct{ deps ListSitesDeps }

type ListSitesDeps struct {
	SiteRepository domain.SiteRepository
}

type ListSitesOutput struct {
	Sites []*domain.Site
}

func NewListSitesUsecase(deps ListSitesDeps) *ListSitesUsecase {
	return &ListSitesUsecase{deps: deps}
}

func (u *ListSitesUsecase) Run(ctx context.Context) (_ ListSitesOutput, err error) {
	defer derrors.Wrap(&err, "site.ListSitesUsecase.Run")
	sites, err := u.deps.SiteRepository.List(ctx)
	if err != nil {
		return ListSitesOutput{}, err
	}
	return ListSitesOutput{Sites: sites}, nil
}
