package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

// FetchOpenGraphUsecase reads the metadata of a registered site's page (GET /api/ogp). The URL is
// compared after normalization.
type FetchOpenGraphUsecase struct{ deps FetchOpenGraphDeps }

type FetchOpenGraphDeps struct {
	SiteRepository domain.SiteRepository
	PageReaderPort port.PageReaderPort
}

type FetchOpenGraphInput struct {
	URL string
}

type FetchOpenGraphOutput struct {
	OpenGraph domain.OpenGraph
}

func NewFetchOpenGraphUsecase(deps FetchOpenGraphDeps) *FetchOpenGraphUsecase {
	return &FetchOpenGraphUsecase{deps: deps}
}

func (u *FetchOpenGraphUsecase) Run(ctx context.Context, input FetchOpenGraphInput) (_ FetchOpenGraphOutput, err error) {
	defer derrors.Wrap(&err, "site.FetchOpenGraphUsecase.Run")
	url, err := domain.NewURL(input.URL)
	if err != nil {
		return FetchOpenGraphOutput{}, ErrNotRegistered
	}
	site, err := u.deps.SiteRepository.FindByURL(ctx, url)
	if err != nil {
		return FetchOpenGraphOutput{}, err
	}
	if site == nil {
		return FetchOpenGraphOutput{}, ErrNotRegistered
	}
	openGraph, err := u.deps.PageReaderPort.OpenGraph(ctx, site)
	if err != nil {
		return FetchOpenGraphOutput{}, err
	}
	return FetchOpenGraphOutput{OpenGraph: openGraph}, nil
}
