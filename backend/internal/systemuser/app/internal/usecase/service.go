// Package usecase holds the system user use cases. It may import only domain, port, platform/secret,
// platform/audit and platform/derrors.
//
// Only an admin or a manager of the system user may change it or its keys (ADR-013). Anyone signed in
// may read them (as in the Python version), but key values are never returned after they are issued.
package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

type Deps struct {
	Tx          port.Transactor
	Audit       port.AuditLog
	SystemUsers domain.Repository
	Accounts    port.Accounts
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

func mayChange(a principal.Principal, u *domain.SystemUser) bool {
	if a.IsAdmin() {
		return true
	}
	id, err := domain.NewAccountID(a.AccountID())
	return err == nil && u.IsManagedBy(id)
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
func (s *Service) Create(ctx context.Context, actor principal.Principal, name string, urls []string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Create")
	n, err := domain.NewName(name)
	if err != nil {
		return nil, err
	}
	us, err := domain.NewApplicationURLs(urls)
	if err != nil {
		return nil, err
	}
	owner, err := domain.NewAccountID(actor.AccountID())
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
		if err := s.d.SystemUsers.Save(ctx, u); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: actor.Audit(), Action: actionCreate, Target: systemUserTarget(id.String()), Result: audit.Success,
			Details: map[string]any{"name": n.String(), "application_urls": urlStrings(u)},
		})
	})
	return s.detail(u, err)
}

func (s *Service) Rename(ctx context.Context, actor principal.Principal, id, name string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Rename")
	return s.detail(s.change(ctx, actor, id, updateOp(id), func(ctx context.Context, u *domain.SystemUser) (*audit.Event, error) {
		n, err := domain.NewName(name)
		if err != nil {
			return nil, err
		}
		if err := s.checkName(ctx, n, u.ID()); err != nil {
			return nil, err
		}
		before := u.Name().String()
		if err := u.Rename(n, s.d.Now()); err != nil {
			return nil, err
		}
		return changed(map[string]any{"name": before}, map[string]any{"name": u.Name().String()}), nil
	}))
}

func (s *Service) AddApplicationURLs(ctx context.Context, actor principal.Principal, id string, urls []string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.AddApplicationURLs")
	return s.detail(s.change(ctx, actor, id, updateOp(id), func(_ context.Context, u *domain.SystemUser) (*audit.Event, error) {
		us, err := domain.NewApplicationURLs(urls)
		if err != nil {
			return nil, err
		}
		before := urlStrings(u)
		if err := u.AddApplicationURLs(us, s.d.Now()); err != nil {
			return nil, err
		}
		return changed(map[string]any{"application_urls": before}, map[string]any{"application_urls": urlStrings(u)}), nil
	}))
}

func (s *Service) RemoveApplicationURLs(ctx context.Context, actor principal.Principal, id string, urls []string) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.RemoveApplicationURLs")
	return s.detail(s.change(ctx, actor, id, updateOp(id), func(_ context.Context, u *domain.SystemUser) (*audit.Event, error) {
		us, err := domain.NewApplicationURLs(urls)
		if err != nil {
			return nil, err
		}
		before := urlStrings(u)
		if err := u.RemoveApplicationURLs(us, s.d.Now()); err != nil {
			return nil, err
		}
		return changed(map[string]any{"application_urls": before}, map[string]any{"application_urls": urlStrings(u)}), nil
	}))
}

func (s *Service) Delete(ctx context.Context, actor principal.Principal, id string) (err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Delete")
	op := operation{action: actionDelete, target: systemUserTarget(id), notAllowed: ErrNotAllowedDelete}
	_, err = s.change(ctx, actor, id, op, func(_ context.Context, u *domain.SystemUser) (*audit.Event, error) {
		if err := u.Delete(s.d.Now()); err != nil {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"name": u.Name().String()}}, nil
	})
	return err
}

// SetActive stops the system user (its access keys no longer get tokens, ADR-013) or lets it run
// again. Repeating it changes nothing and records nothing.
func (s *Service) SetActive(ctx context.Context, actor principal.Principal, id string, active bool) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.SetActive")
	op := operation{action: actionDeactivate, target: systemUserTarget(id), notAllowed: ErrNotAllowedUpdate}
	if active {
		op.action = actionReactivate
	}
	return s.detail(s.change(ctx, actor, id, op, func(_ context.Context, u *domain.SystemUser) (*audit.Event, error) {
		if changed, err := u.SetActive(active, s.d.Now()); err != nil || !changed {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{
			"before": map[string]any{"is_active": !active}, "after": map[string]any{"is_active": active},
		}}, nil
	}))
}

// DeleteWithAccessKeys deletes the system user and its access keys. It is for deleting a user who
// alone managed it (ADR-013 6); the API's delete still refuses a system user with keys.
func (s *Service) DeleteWithAccessKeys(ctx context.Context, actor principal.Principal, id string) (err error) {
	defer derrors.Wrap(&err, "systemuser.Service.DeleteWithAccessKeys")
	op := operation{action: actionDelete, target: systemUserTarget(id), notAllowed: ErrNotAllowedDelete}
	_, err = s.change(ctx, actor, id, op, func(_ context.Context, u *domain.SystemUser) (*audit.Event, error) {
		removed, err := u.DeleteWithAccessKeys(s.d.Now())
		if err != nil {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"name": u.Name().String(), "removed_access_keys": removed}}, nil
	})
	return err
}

// RemoveManagerEverywhere removes the account from the managers of every system user (not deleted)
// and returns their IDs, for deleting the account (ADR-013 6). Each removal is recorded as
// system_users:remove_manager. It does not check for an active manager left: the caller has dealt
// with the system users the account solely manages.
func (s *Service) RemoveManagerEverywhere(ctx context.Context, actor principal.Principal, accountID int64) (_ []string, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.RemoveManagerEverywhere")
	account, err := domain.NewAccountID(accountID)
	if err != nil {
		return nil, nil
	}
	managed, err := s.d.SystemUsers.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(managed))
	for _, m := range managed {
		id := m.ID().String()
		_, err := s.change(ctx, actor, id, managerOp(actionRemoveManager, id, accountID),
			func(_ context.Context, u *domain.SystemUser) (*audit.Event, error) {
				if err := u.RemoveManager(account, s.d.Now()); err != nil {
					return nil, err
				}
				return &audit.Event{Details: map[string]any{"account_id": accountID}}, nil
			})
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// SolelyManaged returns the system users (not deleted) that the account manages and that have no other
// active manager: deactivating or deleting the account would leave them unmanaged (ADR-013).
func (s *Service) SolelyManaged(ctx context.Context, accountID int64) (_ []*domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.SolelyManaged")
	account, err := domain.NewAccountID(accountID)
	if err != nil {
		return nil, nil
	}
	managed, err := s.d.SystemUsers.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return nil, err
	}
	var out []*domain.SystemUser
	for _, u := range managed {
		others, err := s.hasOtherActiveManager(ctx, u, account)
		if err != nil {
			return nil, err
		}
		if !others {
			out = append(out, u)
		}
	}
	return out, nil
}

// hasOtherActiveManager leaves out the account itself, whose state may be changing in this transaction.
func (s *Service) hasOtherActiveManager(ctx context.Context, u *domain.SystemUser, account domain.AccountID) (bool, error) {
	for _, m := range u.Managers() {
		if m == account {
			continue
		}
		active, err := s.d.Accounts.IsActive(ctx, m.Int64())
		if err != nil || active {
			return active, err
		}
	}
	return false, nil
}

// AddManager lets the account change the system user. Adding a manager twice records nothing.
func (s *Service) AddManager(ctx context.Context, actor principal.Principal, id string, accountID int64) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.AddManager")
	op := managerOp(actionAddManager, id, accountID)
	return s.detail(s.change(ctx, actor, id, op, func(ctx context.Context, u *domain.SystemUser) (*audit.Event, error) {
		account, err := domain.NewAccountID(accountID)
		if err != nil {
			return nil, ErrManagerNotFound
		}
		active, err := s.d.Accounts.IsActive(ctx, accountID)
		if err != nil {
			return nil, err
		}
		if !active {
			return nil, ErrManagerNotFound
		}
		added, err := u.AddManager(account, s.d.Now())
		if err != nil || !added {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"account_id": accountID}}, nil
	}))
}

// RemoveManager refuses to leave the system user without a manager whose account is active (ADR-013).
// Managers may remove themselves.
func (s *Service) RemoveManager(ctx context.Context, actor principal.Principal, id string, accountID int64) (_ *Detail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.RemoveManager")
	op := managerOp(actionRemoveManager, id, accountID)
	return s.detail(s.change(ctx, actor, id, op, func(ctx context.Context, u *domain.SystemUser) (*audit.Event, error) {
		account, err := domain.NewAccountID(accountID)
		if err != nil {
			return nil, domain.ErrNotManager
		}
		if err := u.RemoveManager(account, s.d.Now()); err != nil {
			return nil, err
		}
		if err := s.checkActiveManager(ctx, u); err != nil {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"account_id": accountID}}, nil
	}))
}

func (s *Service) checkActiveManager(ctx context.Context, u *domain.SystemUser) error {
	for _, m := range u.Managers() {
		active, err := s.d.Accounts.IsActive(ctx, m.Int64())
		if err != nil || active {
			return err
		}
	}
	return ErrNoActiveManagerLeft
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

func (s *Service) IssueAccessKey(ctx context.Context, actor principal.Principal, id string, in AccessKeyInput) (_ *IssuedAccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.IssueAccessKey")
	var issued *IssuedAccessKey
	// The key has no ID until it is issued, so a refusal names the system user in the details.
	op := operation{action: actionCreateKey, details: map[string]any{"system_user_id": id}, notAllowed: ErrNotAllowedIssueKey}
	_, err = s.change(ctx, actor, id, op, func(ctx context.Context, u *domain.SystemUser) (*audit.Event, error) {
		name, err := domain.NewAccessKeyName(in.Name)
		if err != nil {
			return nil, err
		}
		lifetime, err := domain.NewKeyLifetime(in.ExpiresIn, in.ExpiresInUnit)
		if err != nil {
			return nil, err
		}
		creator, err := domain.NewAccountID(actor.AccountID())
		if err != nil {
			return nil, err
		}
		random, err := secret.RandomString(domain.AccessKeySecretRandomLength)
		if err != nil {
			return nil, err
		}
		sec, err := domain.NewAccessKeySecret(random)
		if err != nil {
			return nil, err
		}
		kid, err := s.d.SystemUsers.NextAccessKeyID(ctx)
		if err != nil {
			return nil, err
		}
		k, err := u.IssueAccessKey(kid, name, domain.NewDescription(in.Description), sec, creator, lifetime, s.d.Now())
		if err != nil {
			return nil, err
		}
		issued = &IssuedAccessKey{Key: k, Secret: sec}
		return &audit.Event{Target: accessKeyTarget(kid.String()), Details: map[string]any{
			"system_user_id": id, "name": k.Name().String(), "expires_at": timeValue(k.ExpiresAt()),
		}}, nil
	})
	return issued, err
}

// SetAccessKeyActive leaves the key as it is if active is nil. As in the Python version, it does not
// check whether the system user is deleted.
func (s *Service) SetAccessKeyActive(ctx context.Context, actor principal.Principal, id, keyID string, active *bool) (_ *domain.AccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.SetAccessKeyActive")
	var key *domain.AccessKey
	op := keyOp(actionUpdateKey, id, keyID, ErrNotAllowedUpdateKey)
	err = s.changeAny(ctx, actor, id, op, func(_ context.Context, u *domain.SystemUser) (*audit.Event, error) {
		kid, err := domain.NewAccessKeyID(keyID)
		if err != nil {
			return nil, domain.ErrAccessKeyNotFound
		}
		now := s.d.Now()
		if key, err = u.AccessKey(kid, now); err != nil || active == nil {
			return nil, err
		}
		before := key.IsActive()
		if key, err = u.SetAccessKeyActive(kid, *active, now); err != nil {
			return nil, err
		}
		e := changed(map[string]any{"is_active": before}, map[string]any{"is_active": key.IsActive()})
		if e != nil {
			e.Details["system_user_id"] = id
		}
		return e, nil
	})
	return key, err
}

// RemoveAccessKey does not check whether the system user is deleted, as in the Python version.
func (s *Service) RemoveAccessKey(ctx context.Context, actor principal.Principal, id, keyID string) (err error) {
	defer derrors.Wrap(&err, "systemuser.Service.RemoveAccessKey")
	op := keyOp(actionDeleteKey, id, keyID, ErrNotAllowedRemoveKey)
	return s.changeAny(ctx, actor, id, op, func(_ context.Context, u *domain.SystemUser) (*audit.Event, error) {
		kid, err := domain.NewAccessKeyID(keyID)
		if err != nil {
			return nil, domain.ErrAccessKeyNotFound
		}
		k, err := u.AccessKey(kid, s.d.Now())
		if err != nil {
			return nil, err
		}
		if err := u.RemoveAccessKey(kid, s.d.Now()); err != nil {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"system_user_id": id, "name": k.Name().String()}}, nil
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

// operation names a change for the permission check and the audit log.
type operation struct {
	action     string
	target     *audit.Target
	details    map[string]any // of a refusal; see audit.DenyWith
	notAllowed error
}

func (op operation) deny() error {
	return audit.DenyWith(op.notAllowed, op.action, op.target, op.details)
}

func updateOp(id string) operation {
	return operation{action: actionUpdate, target: systemUserTarget(id), notAllowed: ErrNotAllowedUpdate}
}

func managerOp(action, id string, accountID int64) operation {
	return operation{action: action, target: systemUserTarget(id), details: map[string]any{"account_id": accountID},
		notAllowed: ErrNotAllowedUpdate}
}

func keyOp(action, id, keyID string, notAllowed error) operation {
	return operation{action: action, target: accessKeyTarget(keyID), details: map[string]any{"system_user_id": id}, notAllowed: notAllowed}
}

// change runs fn on a system user that is not deleted, after checking the permission, and saves it.
// The system user stays locked until the change is saved.
func (s *Service) change(ctx context.Context, actor principal.Principal, id string, op operation,
	fn func(context.Context, *domain.SystemUser) (*audit.Event, error)) (*domain.SystemUser, error) {
	var out *domain.SystemUser
	err := s.withLocked(ctx, actor, id, false, op, func(ctx context.Context, u *domain.SystemUser) (*audit.Event, error) {
		e, err := fn(ctx, u)
		if err != nil {
			if errors.Is(err, domain.ErrDeleted) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		out = u
		return e, nil
	})
	return out, err
}

// changeAny is change for operations that the Python version allows on deleted system users.
func (s *Service) changeAny(ctx context.Context, actor principal.Principal, id string, op operation,
	fn func(context.Context, *domain.SystemUser) (*audit.Event, error)) error {
	return s.withLocked(ctx, actor, id, true, op, fn)
}

// withLocked saves the system user with fn's audit event in one transaction. fn returns the event's
// details (and target, if not op's), or nil when nothing changed and there is nothing to record.
func (s *Service) withLocked(ctx context.Context, actor principal.Principal, id string, withDeleted bool, op operation,
	fn func(context.Context, *domain.SystemUser) (*audit.Event, error)) error {
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		u, err := s.find(ctx, id, withDeleted)
		if err != nil {
			return err
		}
		if !mayChange(actor, u) {
			return op.deny()
		}
		e, err := fn(ctx, u)
		if err != nil {
			return err
		}
		if err := s.d.SystemUsers.Save(ctx, u); err != nil {
			return err
		}
		if e == nil {
			return nil
		}
		e.Actor, e.Action, e.Result = actor.Audit(), op.action, audit.Success
		if e.Target == nil {
			e.Target = op.target
		}
		return s.d.Audit.Record(ctx, *e)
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
