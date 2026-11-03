// Package usecase holds the organization use cases. It may import only domain, port and platform/derrors.
package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type Deps struct {
	Tx            port.Transactor
	Locker        port.Locker
	Organizations domain.Repository
	Names         port.NameReader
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

// treeLock serializes changes to the tree, so that two additions cannot both pass the duplicate check.
const treeLock = "organization.tree"

func (s *Service) List(ctx context.Context) (_ []*domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Service.List")
	return s.d.Organizations.List(ctx)
}

func (s *Service) Detail(ctx context.Context, id int64) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "organization.Service.Detail")
	o, err := s.find(ctx, id)
	if err != nil {
		return nil, err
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
	return s.tree(ctx, id, s.d.Organizations.Ancestors)
}

// Children returns id and every organization below it.
func (s *Service) Children(ctx context.Context, id int64) (_ []*domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Service.Children")
	return s.tree(ctx, id, s.d.Organizations.Descendants)
}

func (s *Service) tree(ctx context.Context, id int64, read func(context.Context, domain.ID) ([]*domain.Organization, error)) ([]*domain.Organization, error) {
	oid, err := domain.NewID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	orgs, err := read(ctx, oid)
	if err != nil {
		return nil, err
	}
	if len(orgs) == 0 {
		return nil, ErrNotFound
	}
	return orgs, nil
}

func (s *Service) Add(ctx context.Context, actor Actor, name string, parent *int64) (_ *domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Service.Add")
	if !actor.IsAdmin {
		return nil, ErrNotAllowedAdd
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
	var created *domain.Organization
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Locker.Lock(ctx, treeLock); err != nil {
			return err
		}
		existing, err := s.d.Organizations.List(ctx)
		if err != nil {
			return err
		}
		id, err := s.d.Organizations.NextID(ctx)
		if err != nil {
			return err
		}
		o, err := domain.NewOrganization(id, n, parentID)
		if err != nil {
			return err
		}
		if err := domain.CheckAddition(existing, o); err != nil {
			return err
		}
		created = o
		return s.d.Organizations.Create(ctx, o)
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Service) Remove(ctx context.Context, actor Actor, id int64) (err error) {
	defer derrors.Wrap(&err, "organization.Service.Remove")
	if !actor.IsAdmin {
		return ErrNotAllowedRemove
	}
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Locker.Lock(ctx, treeLock); err != nil {
			return err
		}
		o, err := s.find(ctx, id)
		if err != nil {
			return err
		}
		descendants, err := s.d.Organizations.Descendants(ctx, o.ID())
		if err != nil {
			return err
		}
		if err := domain.CheckRemoval(descendants); err != nil {
			return err
		}
		return s.d.Organizations.Delete(ctx, o.ID())
	})
}

// Exists reports whether a not deleted organization has the ID (used by the account context).
func (s *Service) Exists(ctx context.Context, id int64) (_ bool, err error) {
	defer derrors.Wrap(&err, "organization.Service.Exists")
	o, err := s.find(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return o != nil, err
}

func (s *Service) Names(ctx context.Context, id int64) (_ *port.Names, err error) {
	defer derrors.Wrap(&err, "organization.Service.Names")
	return s.d.Names.Names(ctx, id)
}

func (s *Service) NamesOf(ctx context.Context, ids []int64) (_ map[int64]string, err error) {
	defer derrors.Wrap(&err, "organization.Service.NamesOf")
	return s.d.Names.NamesOf(ctx, ids)
}

func (s *Service) find(ctx context.Context, id int64) (*domain.Organization, error) {
	oid, err := domain.NewID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	o, err := s.d.Organizations.Find(ctx, oid)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, ErrNotFound
	}
	return o, nil
}
