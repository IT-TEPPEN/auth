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
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

type Deps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	AccountStatusPort    port.AccountStatusPort
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

// Service holds the use cases that have not been split into one type each yet (ADR-007). Its
// change and withLocked go with it.
type Service struct{ deps Deps }

func NewService(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &Service{deps: deps}
}

// DeleteWithAccessKeys deletes the system user and its access keys. It is for deleting a user who
// alone managed it (ADR-013 6); the API's delete still refuses a system user with keys.
func (s *Service) DeleteWithAccessKeys(ctx context.Context, actor principal.Principal, id string) (err error) {
	defer derrors.Wrap(&err, "systemuser.Service.DeleteWithAccessKeys")
	op := operation{action: actionDelete, target: systemUserTarget(id), notAllowed: ErrNotAllowedDelete}
	_, err = s.change(ctx, actor, id, op, func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
		removed, err := systemUser.DeleteWithAccessKeys(s.deps.Now())
		if err != nil {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"name": systemUser.Name().String(), "removed_access_keys": removed}}, nil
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
	managed, err := s.deps.SystemUserRepository.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(managed))
	for _, managedSystemUser := range managed {
		id := managedSystemUser.ID().String()
		_, err := s.change(ctx, actor, id, managerOp(actionRemoveManager, id, accountID),
			func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
				if err := systemUser.RemoveManager(account, s.deps.Now()); err != nil {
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
	managed, err := s.deps.SystemUserRepository.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return nil, err
	}
	var solelyManaged []*domain.SystemUser
	for _, systemUser := range managed {
		others, err := s.hasOtherActiveManager(ctx, systemUser, account)
		if err != nil {
			return nil, err
		}
		if !others {
			solelyManaged = append(solelyManaged, systemUser)
		}
	}
	return solelyManaged, nil
}

// hasOtherActiveManager leaves out the account itself, whose state may be changing in this transaction.
func (s *Service) hasOtherActiveManager(ctx context.Context, systemUser *domain.SystemUser, account domain.AccountID) (bool, error) {
	for _, manager := range systemUser.Managers() {
		if manager == account {
			continue
		}
		active, err := s.deps.AccountStatusPort.IsActive(ctx, manager.Int64())
		if err != nil || active {
			return active, err
		}
	}
	return false, nil
}

// Authenticate returns the system user of a usable access key (domain.ErrInvalidAccessKey otherwise).
func (s *Service) Authenticate(ctx context.Context, rawKey string) (_ *domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.Authenticate")
	hash := domain.HashAccessKey(rawKey)
	systemUser, err := s.deps.SystemUserRepository.FindByAccessKey(ctx, hash)
	if err != nil {
		return nil, err
	}
	if systemUser == nil {
		return nil, domain.ErrInvalidAccessKey
	}
	if _, err := systemUser.Authenticate(hash, s.deps.Now()); err != nil {
		return nil, err
	}
	return systemUser, nil
}

// find returns ErrNotFound for an unknown or malformed ID, and for a deleted system user unless withDeleted.
func (s *Service) find(ctx context.Context, id string, withDeleted bool) (*domain.SystemUser, error) {
	systemUserID, err := domain.NewID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	systemUser, err := s.deps.SystemUserRepository.Find(ctx, systemUserID)
	if err != nil {
		return nil, err
	}
	if systemUser == nil || (!withDeleted && systemUser.IsDeleted()) {
		return nil, ErrNotFound
	}
	return systemUser, nil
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

func managerOp(action, id string, accountID int64) operation {
	return operation{action: action, target: systemUserTarget(id), details: map[string]any{"account_id": accountID},
		notAllowed: ErrNotAllowedUpdate}
}

// change runs fn on a system user that is not deleted, after checking the permission, and saves it.
// The system user stays locked until the change is saved.
func (s *Service) change(ctx context.Context, actor principal.Principal, id string, op operation,
	fn func(context.Context, *domain.SystemUser) (*audit.Event, error)) (*domain.SystemUser, error) {
	var changedSystemUser *domain.SystemUser
	err := s.withLocked(ctx, actor, id, false, op, func(ctx context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
		event, err := fn(ctx, systemUser)
		if err != nil {
			if errors.Is(err, domain.ErrDeleted) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		changedSystemUser = systemUser
		return event, nil
	})
	return changedSystemUser, err
}

// withLocked saves the system user with fn's audit event in one transaction. fn returns the event's
// details (and target, if not op's), or nil when nothing changed and there is nothing to record.
func (s *Service) withLocked(ctx context.Context, actor principal.Principal, id string, withDeleted bool, op operation,
	fn func(context.Context, *domain.SystemUser) (*audit.Event, error)) error {
	return s.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err := s.find(ctx, id, withDeleted)
		if err != nil {
			return err
		}
		if !mayChange(actor, systemUser) {
			return op.deny()
		}
		event, err := fn(ctx, systemUser)
		if err != nil {
			return err
		}
		if err := s.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}
		if event == nil {
			return nil
		}
		event.Actor, event.Action, event.Result = actor.Audit(), op.action, audit.Success
		if event.Target == nil {
			event.Target = op.target
		}
		return s.deps.AuditLogPort.Record(ctx, *event)
	})
}
