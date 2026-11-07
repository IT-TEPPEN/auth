// Package usecase holds the system user use cases. It may import only domain, port, platform/secret
// and platform/derrors.
//
// Only an admin or the owner may change a system user or its keys. Anyone signed in may read them
// (as in the Python version), but key values are never returned after they are issued.
package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

type Deps struct {
	Tx          port.Transactor
	SystemUsers domain.Repository
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

type Service struct{ d Deps }

func NewService(d Deps) *Service {
	if d.Now == nil {
		// PostgreSQL keeps microseconds; truncating keeps responses equal to what is read back later.
		d.Now = func() time.Time { return time.Now().Truncate(time.Microsecond) }
	}
	return &Service{d: d}
}

// Actor is the signed-in user, taken from the access token.
type Actor struct {
	AccountID int64
	IsAdmin   bool
}

func (a Actor) mayChange(u *domain.SystemUser) bool {
	return a.IsAdmin || u.Owner().Int64() == a.AccountID
}

// Detail is a system user with its keys that have not expired.
type Detail struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey
}

func (s *Service) detail(u *domain.SystemUser, err error) (*Detail, error) {
	if err != nil {
		return nil, err
	}
	return &Detail{SystemUser: u, AccessKeys: u.AccessKeys(s.d.Now())}, nil
}

// ListQuery is the list filter. An owner that is not a valid account ID matches nothing.
type ListQuery struct {
	Owner   *int64
	Active  domain.TriState
	Deleted domain.TriState
}

func (s *Service) List(ctx context.Context, q ListQuery) (_ []*domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.List")
	f := domain.Filter{Active: q.Active, Deleted: q.Deleted}
	if q.Owner != nil {
		owner, err := domain.NewAccountID(*q.Owner)
		if err != nil {
			return nil, nil
		}
		f.Owner = &owner
	}
	return s.d.SystemUsers.List(ctx, f)
}

// Get returns deleted system users too.
func (s *Service) Get(ctx context.Context, id string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Get")
	return s.detail(s.find(ctx, id, true))
}

// AccessKeys returns the unexpired keys. As in the Python version, an unknown system user has none (not an error).
func (s *Service) AccessKeys(ctx context.Context, id string) (_ []*domain.AccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.AccessKeys")
	u, err := s.find(ctx, id, true)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return u.AccessKeys(s.d.Now()), nil
}

func (s *Service) AccessKey(ctx context.Context, id, keyID string) (_ *domain.AccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.AccessKey")
	u, err := s.find(ctx, id, true)
	if err != nil {
		return nil, err
	}
	kid, err := domain.NewAccessKeyID(keyID)
	if err != nil {
		return nil, domain.ErrAccessKeyNotFound
	}
	return u.AccessKey(kid, s.d.Now())
}

// Create checks the input before the name's uniqueness, as the Python version does.
func (s *Service) Create(ctx context.Context, actor Actor, name string, urls []string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Create")
	n, err := domain.NewName(name)
	if err != nil {
		return nil, err
	}
	us, err := domain.NewApplicationURLs(urls)
	if err != nil {
		return nil, err
	}
	owner, err := domain.NewAccountID(actor.AccountID)
	if err != nil {
		return nil, err
	}
	var u *domain.SystemUser
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		id, err := s.d.SystemUsers.NextID(ctx)
		if err != nil {
			return err
		}
		if err := s.checkName(ctx, n, id); err != nil {
			return err
		}
		if u, err = domain.NewSystemUser(id, n, owner, us, s.d.Now()); err != nil {
			return err
		}
		return s.d.SystemUsers.Save(ctx, u)
	})
	return s.detail(u, err)
}

func (s *Service) Rename(ctx context.Context, actor Actor, id, name string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Rename")
	return s.detail(s.change(ctx, actor, id, ErrNotAllowedUpdate, func(ctx context.Context, u *domain.SystemUser) error {
		n, err := domain.NewName(name)
		if err != nil {
			return err
		}
		if err := s.checkName(ctx, n, u.ID()); err != nil {
			return err
		}
		return u.Rename(n, s.d.Now())
	}))
}

func (s *Service) AddApplicationURLs(ctx context.Context, actor Actor, id string, urls []string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.AddApplicationURLs")
	return s.detail(s.change(ctx, actor, id, ErrNotAllowedUpdate, func(_ context.Context, u *domain.SystemUser) error {
		us, err := domain.NewApplicationURLs(urls)
		if err != nil {
			return err
		}
		return u.AddApplicationURLs(us, s.d.Now())
	}))
}

func (s *Service) RemoveApplicationURLs(ctx context.Context, actor Actor, id string, urls []string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.RemoveApplicationURLs")
	return s.detail(s.change(ctx, actor, id, ErrNotAllowedUpdate, func(_ context.Context, u *domain.SystemUser) error {
		us, err := domain.NewApplicationURLs(urls)
		if err != nil {
			return err
		}
		return u.RemoveApplicationURLs(us, s.d.Now())
	}))
}

func (s *Service) Delete(ctx context.Context, actor Actor, id string) (err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Delete")
	_, err = s.change(ctx, actor, id, ErrNotAllowedDelete, func(_ context.Context, u *domain.SystemUser) error {
		return u.Delete(s.d.Now())
	})
	return err
}

// AccessKeyInput is the request to issue a key. Pointers are fields that may be missing.
type AccessKeyInput struct {
	Name          *string
	Description   *string
	ExpiresIn     *int64
	ExpiresInUnit *string
}

// IssuedAccessKey carries the key's value, which is shown only now.
type IssuedAccessKey struct {
	Key    *domain.AccessKey
	Secret domain.AccessKeySecret
}

func (s *Service) IssueAccessKey(ctx context.Context, actor Actor, id string, in AccessKeyInput) (_ *IssuedAccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.IssueAccessKey")
	var issued *IssuedAccessKey
	_, err = s.change(ctx, actor, id, ErrNotAllowedIssueKey, func(ctx context.Context, u *domain.SystemUser) error {
		name, err := domain.NewAccessKeyName(in.Name)
		if err != nil {
			return err
		}
		lifetime, err := domain.NewKeyLifetime(in.ExpiresIn, in.ExpiresInUnit)
		if err != nil {
			return err
		}
		creator, err := domain.NewAccountID(actor.AccountID)
		if err != nil {
			return err
		}
		random, err := secret.RandomString(domain.AccessKeySecretRandomLength)
		if err != nil {
			return err
		}
		sec, err := domain.NewAccessKeySecret(random)
		if err != nil {
			return err
		}
		kid, err := s.d.SystemUsers.NextAccessKeyID(ctx)
		if err != nil {
			return err
		}
		k, err := u.IssueAccessKey(kid, name, domain.NewDescription(in.Description), sec, creator, lifetime, s.d.Now())
		if err != nil {
			return err
		}
		issued = &IssuedAccessKey{Key: k, Secret: sec}
		return nil
	})
	return issued, err
}

// SetAccessKeyActive leaves the key as it is if active is nil. As in the Python version, it does not
// check whether the system user is deleted.
func (s *Service) SetAccessKeyActive(ctx context.Context, actor Actor, id, keyID string, active *bool) (_ *domain.AccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.SetAccessKeyActive")
	var key *domain.AccessKey
	err = s.changeAny(ctx, actor, id, ErrNotAllowedUpdateKey, func(_ context.Context, u *domain.SystemUser) error {
		kid, err := domain.NewAccessKeyID(keyID)
		if err != nil {
			return domain.ErrAccessKeyNotFound
		}
		now := s.d.Now()
		if active == nil {
			key, err = u.AccessKey(kid, now)
			return err
		}
		key, err = u.SetAccessKeyActive(kid, *active, now)
		return err
	})
	return key, err
}

// RemoveAccessKey does not check whether the system user is deleted, as in the Python version.
func (s *Service) RemoveAccessKey(ctx context.Context, actor Actor, id, keyID string) (err error) {
	defer derrors.Wrap(&err, "systemuser.Service.RemoveAccessKey")
	return s.changeAny(ctx, actor, id, ErrNotAllowedRemoveKey, func(_ context.Context, u *domain.SystemUser) error {
		kid, err := domain.NewAccessKeyID(keyID)
		if err != nil {
			return domain.ErrAccessKeyNotFound
		}
		return u.RemoveAccessKey(kid, s.d.Now())
	})
}

// Authenticate returns the system user of a usable access key (domain.ErrInvalidAccessKey otherwise).
func (s *Service) Authenticate(ctx context.Context, rawKey string) (_ *domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Authenticate")
	hash := domain.HashAccessKey(rawKey)
	u, err := s.d.SystemUsers.FindByAccessKey(ctx, hash)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, domain.ErrInvalidAccessKey
	}
	if _, err := u.Authenticate(hash, s.d.Now()); err != nil {
		return nil, err
	}
	return u, nil
}

// find returns ErrNotFound for an unknown or malformed ID, and for a deleted system user unless withDeleted.
func (s *Service) find(ctx context.Context, id string, withDeleted bool) (*domain.SystemUser, error) {
	sid, err := domain.NewID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	u, err := s.d.SystemUsers.Find(ctx, sid)
	if err != nil {
		return nil, err
	}
	if u == nil || (!withDeleted && u.IsDeleted()) {
		return nil, ErrNotFound
	}
	return u, nil
}

// change runs fn on a system user that is not deleted, after checking the permission, and saves it.
// The system user stays locked until the change is saved.
func (s *Service) change(ctx context.Context, actor Actor, id string, notAllowed error,
	fn func(context.Context, *domain.SystemUser) error) (*domain.SystemUser, error) {
	var out *domain.SystemUser
	err := s.withLocked(ctx, actor, id, false, notAllowed, func(ctx context.Context, u *domain.SystemUser) error {
		if err := fn(ctx, u); err != nil {
			if errors.Is(err, domain.ErrDeleted) {
				return ErrNotFound
			}
			return err
		}
		out = u
		return nil
	})
	return out, err
}

// changeAny is change for operations that the Python version allows on deleted system users.
func (s *Service) changeAny(ctx context.Context, actor Actor, id string, notAllowed error,
	fn func(context.Context, *domain.SystemUser) error) error {
	return s.withLocked(ctx, actor, id, true, notAllowed, fn)
}

func (s *Service) withLocked(ctx context.Context, actor Actor, id string, withDeleted bool, notAllowed error,
	fn func(context.Context, *domain.SystemUser) error) error {
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		u, err := s.find(ctx, id, withDeleted)
		if err != nil {
			return err
		}
		if !actor.mayChange(u) {
			return notAllowed
		}
		if err := fn(ctx, u); err != nil {
			return err
		}
		return s.d.SystemUsers.Save(ctx, u)
	})
}

func (s *Service) checkName(ctx context.Context, name domain.Name, self domain.ID) error {
	taken, err := s.d.SystemUsers.NameTaken(ctx, name, self)
	if err != nil {
		return err
	}
	if taken {
		return domain.ErrDuplicateName
	}
	return nil
}
