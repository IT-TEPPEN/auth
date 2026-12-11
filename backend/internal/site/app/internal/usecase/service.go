// Package usecase holds the site use cases. It may import only domain, port, platform/audit and
// platform/derrors.
package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

type Deps struct {
	TransactorPort port.TransactorPort
	AuditLogPort   port.AuditLogPort
	SiteRepository domain.SiteRepository
	PageReaderPort port.PageReaderPort
}

type Service struct{ deps Deps }

func NewService(deps Deps) *Service { return &Service{deps: deps} }

func (s *Service) List(ctx context.Context) (_ []*domain.Site, err error) {
	defer derrors.Wrap(&err, "site.Service.List")
	return s.deps.SiteRepository.List(ctx)
}

// Add checks the permission before the URL, as the Python version does. A nil URL is invalid.
func (s *Service) Add(ctx context.Context, actor principal.Principal, rawURL *string) (_ *domain.Site, err error) {
	defer derrors.Wrap(&err, "site.Service.Add")
	if !actor.IsAdmin() {
		return nil, audit.Deny(ErrNotAllowedAdd, actionCreate, nil)
	}
	if rawURL == nil {
		return nil, domain.ErrInvalidURL
	}
	url, err := domain.NewURL(*rawURL)
	if err != nil {
		return nil, err
	}
	id, err := s.deps.SiteRepository.NextID(ctx)
	if err != nil {
		return nil, err
	}
	site, err := domain.NewSite(id, url)
	if err != nil {
		return nil, err
	}
	err = s.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.deps.SiteRepository.Create(ctx, site); err != nil {
			return err
		}
		return s.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: actor.Audit(), Action: actionCreate, Target: siteTarget(id.Int64()), Result: audit.Success,
			Details: map[string]any{"url": url.String()},
		})
	})
	if err != nil {
		return nil, err
	}
	return site, nil
}

func (s *Service) Delete(ctx context.Context, actor principal.Principal, id int64) (err error) {
	defer derrors.Wrap(&err, "site.Service.Delete")
	if !actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedDelete, actionDelete, siteTarget(id))
	}
	siteID, err := domain.NewID(id)
	if err != nil {
		return ErrNotFound
	}
	site, err := s.deps.SiteRepository.Find(ctx, siteID)
	if err != nil {
		return err
	}
	if site == nil {
		return ErrNotFound
	}
	return s.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.deps.SiteRepository.Delete(ctx, siteID); err != nil {
			return err
		}
		return s.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: actor.Audit(), Action: actionDelete, Target: siteTarget(id), Result: audit.Success,
			Details: map[string]any{"url": site.URL().String()},
		})
	})
}

// OpenGraph reads the metadata of the page at rawURL, which must be a registered site's URL
// (compared after normalization).
func (s *Service) OpenGraph(ctx context.Context, rawURL string) (_ domain.OpenGraph, err error) {
	defer derrors.Wrap(&err, "site.Service.OpenGraph")
	url, err := domain.NewURL(rawURL)
	if err != nil {
		return domain.OpenGraph{}, ErrNotRegistered
	}
	site, err := s.deps.SiteRepository.FindByURL(ctx, url)
	if err != nil {
		return domain.OpenGraph{}, err
	}
	if site == nil {
		return domain.OpenGraph{}, ErrNotRegistered
	}
	return s.deps.PageReaderPort.OpenGraph(ctx, site)
}
