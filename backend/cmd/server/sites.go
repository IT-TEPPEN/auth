package main

import (
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	siteapp "github.com/IT-TEPPEN/auth/internal/site/app"
	sitehttp "github.com/IT-TEPPEN/auth/internal/site/httpapi"
	siteinfra "github.com/IT-TEPPEN/auth/internal/site/infra"
)

func newSiteUsecases(db *database.DB, auditLog audit.Log) sitehttp.Usecases {
	sites := siteinfra.NewPostgresSiteRepository(db, auditLog)
	return sitehttp.Usecases{
		ListSitesUsecase:  siteapp.NewListSitesUsecase(siteapp.ListSitesDeps{SiteRepository: sites}),
		AddSiteUsecase:    siteapp.NewAddSiteUsecase(siteapp.AddSiteDeps{SiteRepository: sites}),
		DeleteSiteUsecase: siteapp.NewDeleteSiteUsecase(siteapp.DeleteSiteDeps{SiteRepository: sites}),
		FetchOpenGraphUsecase: siteapp.NewFetchOpenGraphUsecase(siteapp.FetchOpenGraphDeps{
			SiteRepository: sites, PageReaderPort: siteinfra.NewOGPPageReader(),
		}),
	}
}
