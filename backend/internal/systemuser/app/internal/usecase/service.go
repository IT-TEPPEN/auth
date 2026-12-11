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
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	AccountStatusPort    port.AccountStatusPort
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

type Service struct{ deps Deps }

func NewService(deps Deps) *Service {
	deps.Now = nowOrDefault(deps.Now)
	return &Service{deps: deps}
}

func (s *Service) changer() systemUserChanger {
	return newSystemUserChanger(s.deps.TransactorPort, s.deps.AuditLogPort, s.deps.SystemUserRepository)
}

func (s *Service) detail(systemUser *domain.SystemUser, err error) (*SystemUserDetail, error) {
	if err != nil {
		return nil, err
	}
	detail := newSystemUserDetail(systemUser, s.deps.Now())
	return &detail, nil
}

// AccessKeys returns the unexpired keys. As in the Python version, an unknown system user has none (not an error).
func (s *Service) AccessKeys(ctx context.Context, id string) (_ []*domain.AccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.AccessKeys")
	systemUser, err := findSystemUser(ctx, s.deps.SystemUserRepository, id, true)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return systemUser.AccessKeys(s.deps.Now()), nil
}

func (s *Service) AccessKey(ctx context.Context, id, keyID string) (_ *domain.AccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.AccessKey")
	systemUser, err := findSystemUser(ctx, s.deps.SystemUserRepository, id, true)
	if err != nil {
		return nil, err
	}
	accessKeyID, err := domain.NewAccessKeyID(keyID)
	if err != nil {
		return nil, domain.ErrAccessKeyNotFound
	}
	return systemUser.AccessKey(accessKeyID, s.deps.Now())
}

// DeleteWithAccessKeys deletes the system user and its access keys. It is for deleting a user who
// alone managed it (ADR-013 6); the API's delete still refuses a system user with keys.
func (s *Service) DeleteWithAccessKeys(ctx context.Context, actor principal.Principal, id string) (err error) {
	defer derrors.Wrap(&err, "systemuser.Service.DeleteWithAccessKeys")
	op := operation{action: actionDelete, target: systemUserTarget(id), notAllowed: ErrNotAllowedDelete}
	_, err = s.changer().change(ctx, actor, id, op, func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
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
		_, err := s.changer().change(ctx, actor, id, managerOp(actionRemoveManager, id, accountID),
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

// AddManager lets the account change the system user. Adding a manager twice records nothing.
func (s *Service) AddManager(ctx context.Context, actor principal.Principal, id string, accountID int64) (_ *SystemUserDetail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.AddManager")
	op := managerOp(actionAddManager, id, accountID)
	return s.detail(s.changer().change(ctx, actor, id, op, func(ctx context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
		account, err := domain.NewAccountID(accountID)
		if err != nil {
			return nil, ErrManagerNotFound
		}
		active, err := s.deps.AccountStatusPort.IsActive(ctx, accountID)
		if err != nil {
			return nil, err
		}
		if !active {
			return nil, ErrManagerNotFound
		}
		added, err := systemUser.AddManager(account, s.deps.Now())
		if err != nil || !added {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"account_id": accountID}}, nil
	}))
}

// RemoveManager refuses to leave the system user without a manager whose account is active (ADR-013).
// Managers may remove themselves.
func (s *Service) RemoveManager(ctx context.Context, actor principal.Principal, id string, accountID int64) (_ *SystemUserDetail, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.RemoveManager")
	op := managerOp(actionRemoveManager, id, accountID)
	return s.detail(s.changer().change(ctx, actor, id, op, func(ctx context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
		account, err := domain.NewAccountID(accountID)
		if err != nil {
			return nil, domain.ErrNotManager
		}
		if err := systemUser.RemoveManager(account, s.deps.Now()); err != nil {
			return nil, err
		}
		if err := s.checkActiveManager(ctx, systemUser); err != nil {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"account_id": accountID}}, nil
	}))
}

func (s *Service) checkActiveManager(ctx context.Context, systemUser *domain.SystemUser) error {
	for _, manager := range systemUser.Managers() {
		active, err := s.deps.AccountStatusPort.IsActive(ctx, manager.Int64())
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

func (s *Service) IssueAccessKey(ctx context.Context, actor principal.Principal, id string, input AccessKeyInput) (_ *IssuedAccessKey, err error) {
	defer derrors.Wrap(&err, "systemuser.Service.IssueAccessKey")
	var issued *IssuedAccessKey
	// The key has no ID until it is issued, so a refusal names the system user in the details.
	op := operation{action: actionCreateKey, details: map[string]any{"system_user_id": id}, notAllowed: ErrNotAllowedIssueKey}
	_, err = s.changer().change(ctx, actor, id, op, func(ctx context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
		name, err := domain.NewAccessKeyName(input.Name)
		if err != nil {
			return nil, err
		}
		lifetime, err := domain.NewKeyLifetime(input.ExpiresIn, input.ExpiresInUnit)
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
		accessKeySecret, err := domain.NewAccessKeySecret(random)
		if err != nil {
			return nil, err
		}
		accessKeyID, err := s.deps.SystemUserRepository.NextAccessKeyID(ctx)
		if err != nil {
			return nil, err
		}
		accessKey, err := systemUser.IssueAccessKey(accessKeyID, name, domain.NewDescription(input.Description), accessKeySecret, creator, lifetime, s.deps.Now())
		if err != nil {
			return nil, err
		}
		issued = &IssuedAccessKey{Key: accessKey, Secret: accessKeySecret}
		return &audit.Event{Target: accessKeyTarget(accessKeyID.String()), Details: map[string]any{
			"system_user_id": id, "name": accessKey.Name().String(), "expires_at": timeValue(accessKey.ExpiresAt()),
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
	err = s.changer().changeAny(ctx, actor, id, op, func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
		accessKeyID, err := domain.NewAccessKeyID(keyID)
		if err != nil {
			return nil, domain.ErrAccessKeyNotFound
		}
		now := s.deps.Now()
		if key, err = systemUser.AccessKey(accessKeyID, now); err != nil || active == nil {
			return nil, err
		}
		before := key.IsActive()
		if key, err = systemUser.SetAccessKeyActive(accessKeyID, *active, now); err != nil {
			return nil, err
		}
		event := changed(map[string]any{"is_active": before}, map[string]any{"is_active": key.IsActive()})
		if event != nil {
			event.Details["system_user_id"] = id
		}
		return event, nil
	})
	return key, err
}

// RemoveAccessKey does not check whether the system user is deleted, as in the Python version.
func (s *Service) RemoveAccessKey(ctx context.Context, actor principal.Principal, id, keyID string) (err error) {
	defer derrors.Wrap(&err, "systemuser.Service.RemoveAccessKey")
	op := keyOp(actionDeleteKey, id, keyID, ErrNotAllowedRemoveKey)
	return s.changer().changeAny(ctx, actor, id, op, func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
		accessKeyID, err := domain.NewAccessKeyID(keyID)
		if err != nil {
			return nil, domain.ErrAccessKeyNotFound
		}
		accessKey, err := systemUser.AccessKey(accessKeyID, s.deps.Now())
		if err != nil {
			return nil, err
		}
		if err := systemUser.RemoveAccessKey(accessKeyID, s.deps.Now()); err != nil {
			return nil, err
		}
		return &audit.Event{Details: map[string]any{"system_user_id": id, "name": accessKey.Name().String()}}, nil
	})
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
