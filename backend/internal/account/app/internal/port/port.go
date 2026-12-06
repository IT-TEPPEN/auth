// Package port defines the ports the account use cases depend on (implemented in account/infra).
package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Locker takes a named exclusive lock for the rest of the transaction.
type Locker interface {
	Lock(ctx context.Context, name string) error
}

// AuditLog records an event in the transaction in ctx, if any (ADR-012).
type AuditLog interface {
	Record(ctx context.Context, e audit.Event) error
}

type PasswordHasher interface {
	Hash(ctx context.Context, p domain.Password) (domain.PasswordHash, error)
	// needsRehash means the hash uses an old scheme and should be replaced.
	Verify(ctx context.Context, hash domain.PasswordHash, plain string) (ok, needsRehash bool, err error)
}

type Notifier interface {
	Notify(ctx context.Context, n domain.Notification) error
}

// SessionRevoker ends sessions in the session context.
type SessionRevoker interface {
	// RevokeAll deletes every refresh session of the account and returns how many it deleted.
	RevokeAll(ctx context.Context, accountID int64) (int64, error)
}

// OrganizationDirectory reads organizations from the organization context.
type OrganizationDirectory interface {
	// Exists reports whether a not deleted organization has the ID.
	Exists(ctx context.Context, id int64) (bool, error)
	// NamesOf returns organization names by ID, including deleted organizations (as the Python version does).
	NamesOf(ctx context.Context, ids []int64) (map[int64]string, error)
}
