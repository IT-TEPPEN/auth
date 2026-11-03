// Package port defines the ports of the organization use cases
// (implemented in organization/infra and, for members, in cmd/server).
package port

import "context"

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Locker takes a named exclusive lock for the rest of the transaction.
type Locker interface {
	Lock(ctx context.Context, name string) error
}

type Names struct {
	Name     string
	FullName string // names from the root down to this organization, joined by spaces; empty if it is deleted
}

// NameReader also returns the names of deleted organizations, as the Python version does.
type NameReader interface {
	// Names returns nil if the organization does not exist.
	Names(ctx context.Context, id int64) (*Names, error)
	// NamesOf returns the names of the organizations that exist, by ID.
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
