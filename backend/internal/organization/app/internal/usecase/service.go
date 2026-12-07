// Package usecase holds the organization use cases. It may import only domain, port, platform/audit
// and platform/derrors.
// The hierarchy is small and rarely changed, so each use case loads it whole (ADR-009).
package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type Deps struct {
	Tx            port.Transactor
	Audit         port.AuditLog
	Locker        port.Locker
	Organizations domain.Repository
	History       port.NameHistory
	Members       port.MemberReader
}

type Service struct{ d Deps }

func NewService(d Deps) *Service { return &Service{d: d} }

// Actor is the signed-in user, taken from the access token.
type Actor struct {
	AccountID int64
	IsAdmin   bool
}

type Detail struct {
	Organization *domain.Organization
	Members      []port.Member
}

// hierarchyLock serializes changes, so that each change is checked against the latest hierarchy.
const hierarchyLock = "organization.hierarchy"

func (s *Service) List(ctx context.Context) (_ []*domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Service.List")
	h, err := s.d.Organizations.Load(ctx)
	if err != nil {
		return nil, err
	}
	return h.All(), nil
}

func (s *Service) Detail(ctx context.Context, id int64) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "organization.Service.Detail")
	h, oid, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	o := h.Find(oid)
	if o == nil {
		return nil, domain.ErrNotFound
	}
	members, err := s.d.Members.Members(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Detail{Organization: o, Members: members}, nil
}

// Parents returns the organizations from the top level down to id.
func (s *Service) Parents(ctx context.Context, id int64) (_ []*domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Service.Parents")
	h, oid, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	return h.Path(oid)
}

// Children returns id and every organization below it.
func (s *Service) Children(ctx context.Context, id int64) (_ []*domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Service.Children")
	h, oid, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	return h.Subtree(oid)
}

func (s *Service) Add(ctx context.Context, actor Actor, name string, parent *int64) (_ *domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Service.Add")
	if !actor.IsAdmin {
		return nil, audit.Deny(ErrNotAllowedAdd, actionCreate, nil)
	}
	n, err := domain.NewName(name)
	if err != nil {
		return nil, err
	}
	var parentID *domain.ID
	if parent != nil {
		p, err := domain.NewID(*parent)
		if err != nil {
			return nil, domain.ErrParentNotFound
		}
		parentID = &p
	}
	var added *domain.Organization
	err = s.change(ctx, func(ctx context.Context, h *domain.Hierarchy) (audit.Event, error) {
		id, err := s.d.Organizations.NextID(ctx)
		if err != nil {
			return audit.Event{}, err
		}
		if added, err = h.Add(id, n, parentID); err != nil {
			return audit.Event{}, err
		}
		return audit.Event{
			Actor: actorOf(actor), Action: actionCreate, Target: organizationTarget(id), Result: audit.Success,
			Details: map[string]any{"name": n.String(), "parent_id": parentValue(parentID)},
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return added, nil
}

func (s *Service) Remove(ctx context.Context, actor Actor, id int64) (err error) {
	defer derrors.Wrap(&err, "organization.Service.Remove")
	if !actor.IsAdmin {
		return audit.Deny(ErrNotAllowedRemove, actionDelete, organizationTargetID(id))
	}
	oid, err := domain.NewID(id)
	if err != nil {
		return domain.ErrNotFound
	}
	return s.change(ctx, func(_ context.Context, h *domain.Hierarchy) (audit.Event, error) {
		o := h.Find(oid)
		if err := h.Remove(oid); err != nil {
			return audit.Event{}, err
		}
		return audit.Event{
			Actor: actorOf(actor), Action: actionDelete, Target: organizationTarget(oid), Result: audit.Success,
			Details: map[string]any{"name": o.Name().String()},
		}, nil
	})
}

// Exists reports whether an organization in the hierarchy (not deleted) has the ID (used by the account context).
func (s *Service) Exists(ctx context.Context, id int64) (_ bool, err error) {
	defer derrors.Wrap(&err, "organization.Service.Exists")
	h, oid, err := s.load(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return h.Find(oid) != nil, nil
}

// Names is used for token claims. A deleted organization keeps its name but has no full name,
// as in the Python version. It returns nil if the ID was never used.
func (s *Service) Names(ctx context.Context, id int64) (_ *port.Names, err error) {
	defer derrors.Wrap(&err, "organization.Service.Names")
	h, oid, err := s.load(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if o := h.Find(oid); o != nil {
		full, err := h.FullName(oid)
		if err != nil {
			return nil, err
		}
		return &port.Names{Name: o.Name().String(), FullName: full}, nil
	}
	names, err := s.d.History.NamesOf(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	if name, ok := names[id]; ok {
		return &port.Names{Name: name}, nil
	}
	return nil, nil
}

func (s *Service) NamesOf(ctx context.Context, ids []int64) (_ map[int64]string, err error) {
	defer derrors.Wrap(&err, "organization.Service.NamesOf")
	return s.d.History.NamesOf(ctx, ids)
}

// load returns domain.ErrNotFound for an ID that cannot exist.
func (s *Service) load(ctx context.Context, id int64) (*domain.Hierarchy, domain.ID, error) {
	oid, err := domain.NewID(id)
	if err != nil {
		return nil, oid, domain.ErrNotFound
	}
	h, err := s.d.Organizations.Load(ctx)
	return h, oid, err
}

// change loads the latest hierarchy under the lock, applies fn, and saves the result with fn's audit
// event in one transaction.
func (s *Service) change(ctx context.Context, fn func(context.Context, *domain.Hierarchy) (audit.Event, error)) error {
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Locker.Lock(ctx, hierarchyLock); err != nil {
			return err
		}
		h, err := s.d.Organizations.Load(ctx)
		if err != nil {
			return err
		}
		e, err := fn(ctx, h)
		if err != nil {
			return err
		}
		if err := s.d.Organizations.Save(ctx, h); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, e)
	})
}
