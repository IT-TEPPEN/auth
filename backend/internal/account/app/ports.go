package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// AuditLogPort records an event in the transaction in ctx, if any (ADR-012).
type AuditLogPort interface {
	Record(ctx context.Context, e audit.Event) error
}

type PasswordHasherPort interface {
	Hash(ctx context.Context, p domain.Password) (domain.PasswordHash, error)
	// needsRehash means the hash uses an old scheme and should be replaced.
	Verify(ctx context.Context, hash domain.PasswordHash, plain string) (ok, needsRehash bool, err error)
}

type NotifierPort interface {
	Notify(ctx context.Context, n domain.Notification) error
}

// SessionRevokerPort ends sessions in the session context.
type SessionRevokerPort interface {
	// EndAllSignIns signs the account out everywhere. Apps allowed to act while the person is away go on.
	EndAllSignIns(ctx context.Context, accountID int64) error
	// RevokeAll stops those apps too, and returns how many refresh sessions it deleted.
	RevokeAll(ctx context.Context, accountID int64) (int64, error)
}

// ManagedSystemUsersPort reads and stops system users in the systemuser context (ADR-013 6). It works in the
// transaction in ctx, so that the account and its system users change together.
type ManagedSystemUsersPort interface {
	// SolelyManaged returns the system users (not deleted) whose only active manager is the account,
	// oldest first. The account's own state is not looked at.
	SolelyManaged(ctx context.Context, accountID int64) ([]SystemUserRef, error)
	// Deactivate stops the system user, recorded as done by the actor.
	Deactivate(ctx context.Context, actorID int64, id string) error
	// Delete deletes the system user, recorded as done by the actor.
	Delete(ctx context.Context, actorID int64, id string) error
	// RemoveManager removes the account from the managers of every system user (not deleted) and
	// returns their IDs. The caller has dealt with the ones it solely manages first.
	RemoveManager(ctx context.Context, actorID, accountID int64) ([]string, error)
}

type SystemUserRef struct {
	ID     string
	AppID  string
	Name   string
	Active bool
}

// ManagedGroupsPort reads and changes groups in the group context (ADR-022 §3). It works in the
// transaction in ctx, so that the account and its groups change together.
type ManagedGroupsPort interface {
	// SolelyManaged returns the groups (not deleted) whose only active manager is the account, oldest
	// first. The account's own state is not looked at.
	SolelyManaged(ctx context.Context, accountID int64) ([]GroupRef, error)
	// RemoveAccount takes the account out of every group, off its managers too, recorded as done by
	// the actor, and returns the groups' IDs. The caller has asked SolelyManaged first.
	RemoveAccount(ctx context.Context, actorID, accountID int64) ([]string, error)
	// LeftWithoutManager tells that the actor forced the groups' only active manager out: what the
	// groups own reacts (vault suspends their secret items, ADR-016 §4).
	LeftWithoutManager(ctx context.Context, actorID int64, groupIDs []string) error
}

type GroupRef struct {
	ID   string
	Name string
}

// ManagedAppsPort reads and changes apps in the client context (ADR-026 §1). It works in the
// transaction in ctx, so that the account and its apps change together.
type ManagedAppsPort interface {
	// SolelyOwned returns the apps whose only active owner is the account, oldest first. The account's
	// own state is not looked at.
	SolelyOwned(ctx context.Context, accountID int64) ([]AppRef, error)
	// RemoveOwner takes the account off the owners of every app, recorded as done by the actor. The
	// caller has asked SolelyOwned first.
	RemoveOwner(ctx context.Context, actorID, accountID int64) error
}

type AppRef struct {
	ID   string
	Name string
}

// OrganizationDirectoryPort reads organizations from the organization context.
type OrganizationDirectoryPort interface {
	// Exists reports whether a not deleted organization has the ID.
	Exists(ctx context.Context, id int64) (bool, error)
	// NamesOf returns organization names by ID, including deleted organizations.
	NamesOf(ctx context.Context, ids []int64) (map[int64]string, error)
}
