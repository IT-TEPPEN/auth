// Package port defines the ports of the organization use cases
// (implemented in organization/infra and, for members, in cmd/server).
package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// AuditLog records an event in the transaction in ctx, if any (ADR-012).
type AuditLog interface {
	Record(ctx context.Context, e audit.Event) error
}

// Locker takes a named exclusive lock for the rest of the transaction.
type Locker interface {
	Lock(ctx context.Context, name string) error
}

type Names struct {
	Name     string
	FullName string // names from the top level down to this organization, joined by spaces; empty if it is deleted
}

// NameHistory reads names of organizations, deleted ones included (they stay in issued tokens and user details).
type NameHistory interface {
	// NamesOf returns the names by ID; unknown IDs are left out.
	NamesOf(ctx context.Context, ids []int64) (map[int64]string, error)
}

// Member is a user who belongs to an organization, read from the account context.
type Member struct {
	ID          int64
	EmployeeNum string
	LastName    string
	FirstName   string
	PhsNumber   *string
}

type MemberReader interface {
	Members(ctx context.Context, organizationID int64) ([]Member, error)
}
