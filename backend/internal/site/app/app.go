// Package app is the public entry point of the site context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

// Ports (implemented by infra)

type PageReaderPort = port.PageReaderPort

// Use cases

type (
	ListSitesUsecase = usecase.ListSitesUsecase
	ListSitesDeps    = usecase.ListSitesDeps
	ListSitesOutput  = usecase.ListSitesOutput

	AddSiteUsecase = usecase.AddSiteUsecase
	AddSiteDeps    = usecase.AddSiteDeps
	AddSiteInput   = usecase.AddSiteInput
	AddSiteOutput  = usecase.AddSiteOutput

	DeleteSiteUsecase = usecase.DeleteSiteUsecase
	DeleteSiteDeps    = usecase.DeleteSiteDeps
	DeleteSiteInput   = usecase.DeleteSiteInput

	FetchOpenGraphUsecase = usecase.FetchOpenGraphUsecase
	FetchOpenGraphDeps    = usecase.FetchOpenGraphDeps
	FetchOpenGraphInput   = usecase.FetchOpenGraphInput
	FetchOpenGraphOutput  = usecase.FetchOpenGraphOutput
)

func NewListSitesUsecase(deps ListSitesDeps) *ListSitesUsecase {
	return usecase.NewListSitesUsecase(deps)
}

func NewAddSiteUsecase(deps AddSiteDeps) *AddSiteUsecase { return usecase.NewAddSiteUsecase(deps) }

func NewDeleteSiteUsecase(deps DeleteSiteDeps) *DeleteSiteUsecase {
	return usecase.NewDeleteSiteUsecase(deps)
}

func NewFetchOpenGraphUsecase(deps FetchOpenGraphDeps) *FetchOpenGraphUsecase {
	return usecase.NewFetchOpenGraphUsecase(deps)
}

func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }

// Errors

var (
	ErrNotAllowedAdd    = usecase.ErrNotAllowedAdd
	ErrNotAllowedDelete = usecase.ErrNotAllowedDelete
	ErrNotFound         = usecase.ErrNotFound
	ErrNotRegistered    = usecase.ErrNotRegistered
	ErrPageUnavailable  = usecase.ErrPageUnavailable
)
