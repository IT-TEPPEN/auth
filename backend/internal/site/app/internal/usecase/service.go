// Package usecase holds the site use cases. It may import only domain, port, platform/audit and
// platform/derrors.
package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/site/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

type Deps struct {
	Tx    port.Transactor
	Audit port.AuditLog
	Sites domain.Repository
	Pages port.PageReader
}

type Service struct{ d Deps }

func NewService(d Deps) *Service { return &Service{d: d} }

// Actor is the signed-in user, taken from the access token.
type Actor struct {
	AccountID int64
	IsAdmin   bool
}

func (s *Service) List(ctx context.Context) (_ []*domain.Site, err error) {
	defer derrors.Wrap(&err, "site.Service.List")
	return s.d.Sites.List(ctx)
}

// Add checks the permission before the URL, as the Python version does. A nil URL is invalid.
func (s *Service) Add(ctx context.Context, actor Actor, rawURL *string) (_ *domain.Site, err error) {
	defer derrors.Wrap(&err, "site.Service.Add")
	if !actor.IsAdmin {
		return nil, audit.Deny(ErrNotAllowedAdd, actionCreate, nil)
	}
	if rawURL == nil {
		return nil, domain.ErrInvalidURL
	}
	u, err := domain.NewURL(*rawURL)
	if err != nil {
		return nil, err
	}
	id, err := s.d.Sites.NextID(ctx)
	if err != nil {
		return nil, err
	}
	site, err := domain.NewSite(id, u)
	if err != nil {
		return nil, err
	}
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Sites.Create(ctx, site); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: actorOf(actor), Action: actionCreate, Target: siteTarget(id.Int64()), Result: audit.Success,
			Details: map[string]any{"url": u.String()},
		})
	})
	if err != nil {
		return nil, err
	}
	return site, nil
}

func (s *Service) Delete(ctx context.Context, actor Actor, id int64) (err error) {
	defer derrors.Wrap(&err, "site.Service.Delete")
	if !actor.IsAdmin {
		return audit.Deny(ErrNotAllowedDelete, actionDelete, siteTarget(id))
	}
	sid, err := domain.NewID(id)
	if err != nil {
		return ErrNotFound
	}
	site, err := s.d.Sites.Find(ctx, sid)
	if err != nil {
		return err
	}
	if site == nil {
		return ErrNotFound
	}
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Sites.Delete(ctx, sid); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: actorOf(actor), Action: actionDelete, Target: siteTarget(id), Result: audit.Success,
			Details: map[string]any{"url": site.URL().String()},
		})
	})
}

// OpenGraph reads the metadata of the page at rawURL, which must be a registered site's URL
// (compared after normalization).
func (s *Service) OpenGraph(ctx context.Context, rawURL string) (_ domain.OpenGraph, err error) {
	defer derrors.Wrap(&err, "site.Service.OpenGraph")
	u, err := domain.NewURL(rawURL)
	if err != nil {
		return domain.OpenGraph{}, ErrNotRegistered
	}
	site, err := s.d.Sites.FindByURL(ctx, u)
	if err != nil {
		return domain.OpenGraph{}, err
	}
	if site == nil {
		return domain.OpenGraph{}, ErrNotRegistered
	}
	return s.d.Pages.OpenGraph(ctx, site)
}
