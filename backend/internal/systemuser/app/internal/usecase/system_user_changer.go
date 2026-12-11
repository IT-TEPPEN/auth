package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// systemUserChanger is what the use cases that change one system user share: in one transaction it
// locks the system user, checks the permission, runs the change, saves it and records the audit event.
// It is not a use case.
type systemUserChanger struct{ deps systemUserChangerDeps }

type systemUserChangerDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
}

func newSystemUserChanger(transactorPort port.TransactorPort, auditLogPort port.AuditLogPort,
	systemUserRepository domain.SystemUserRepository) systemUserChanger {
	return systemUserChanger{deps: systemUserChangerDeps{
		TransactorPort: transactorPort, AuditLogPort: auditLogPort, SystemUserRepository: systemUserRepository,
	}}
}

// changeFunc changes the system user and returns the audit event's details (and target, if not the
// operation's), or nil when nothing changed and there is nothing to record.
type changeFunc func(ctx context.Context, systemUser *domain.SystemUser) (*audit.Event, error)

// change runs fn on a system user that is not deleted. The system user stays locked until the change is saved.
func (c systemUserChanger) change(ctx context.Context, actor principal.Principal, id string, op operation,
	fn changeFunc) (*domain.SystemUser, error) {
	var changedSystemUser *domain.SystemUser
	err := c.withLocked(ctx, actor, id, false, op, func(ctx context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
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

// changeAny is change for operations that the Python version allows on deleted system users.
func (c systemUserChanger) changeAny(ctx context.Context, actor principal.Principal, id string, op operation,
	fn changeFunc) error {
	return c.withLocked(ctx, actor, id, true, op, fn)
}

func (c systemUserChanger) withLocked(ctx context.Context, actor principal.Principal, id string, withDeleted bool,
	op operation, fn changeFunc) error {
	return c.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err := findSystemUser(ctx, c.deps.SystemUserRepository, id, withDeleted)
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
		if err := c.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}
		if event == nil {
			return nil
		}
		event.Actor, event.Action, event.Result = actor.Audit(), op.action, audit.Success
		if event.Target == nil {
			event.Target = op.target
		}
		return c.deps.AuditLogPort.Record(ctx, *event)
	})
}

func mayChange(actor principal.Principal, systemUser *domain.SystemUser) bool {
	if actor.IsAdmin() {
		return true
	}
	id, err := domain.NewAccountID(actor.AccountID())
	return err == nil && systemUser.IsManagedBy(id)
}

// findSystemUser returns ErrNotFound for an unknown or malformed ID, and for a deleted system user
// unless withDeleted.
func findSystemUser(ctx context.Context, systemUserRepository domain.SystemUserRepository, id string,
	withDeleted bool) (*domain.SystemUser, error) {
	systemUserID, err := domain.NewID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	systemUser, err := systemUserRepository.Find(ctx, systemUserID)
	if err != nil {
		return nil, err
	}
	if systemUser == nil || (!withDeleted && systemUser.IsDeleted()) {
		return nil, ErrNotFound
	}
	return systemUser, nil
}

// checkNameFree refuses a name that another system user (deleted ones included) has.
func checkNameFree(ctx context.Context, systemUserRepository domain.SystemUserRepository, name domain.Name,
	self domain.ID) error {
	taken, err := systemUserRepository.NameTaken(ctx, name, self)
	if err != nil {
		return err
	}
	if taken {
		return domain.ErrDuplicateName
	}
	return nil
}

// SystemUserDetail is a system user with its keys that have not expired.
type SystemUserDetail struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey
}

func newSystemUserDetail(systemUser *domain.SystemUser, now time.Time) SystemUserDetail {
	return SystemUserDetail{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(now)}
}

// nowOrDefault returns now, or time.Now in microseconds if now is nil. PostgreSQL keeps microseconds;
// truncating keeps responses equal to what is read back later.
func nowOrDefault(now func() time.Time) func() time.Time {
	if now != nil {
		return now
	}
	return func() time.Time { return time.Now().Truncate(time.Microsecond) }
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
