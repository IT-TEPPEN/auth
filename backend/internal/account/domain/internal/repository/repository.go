// Package repository defines the account repositories (implemented in account/infra).
// It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

type AccountRepository interface {
	// NextID issues the ID before the entity is created.
	NextID(ctx context.Context) (value.ID, error)
	// FindByEmail ignores case (addresses are unique without regard to case) and deleted accounts, whose
	// addresses are free for new ones. It returns nil if not found.
	FindByEmail(ctx context.Context, email string) (*model.Account, error)
	// FindByPasswordLink finds the account that holds the link identified by secret, working or not.
	// It returns nil if not found.
	FindByPasswordLink(ctx context.Context, secret value.TokenSecret) (*model.Account, error)
	// FindByID returns deleted accounts too, and nil if not found.
	FindByID(ctx context.Context, id value.ID) (*model.Account, error)
	// Create returns model.ErrDuplicateEmail or model.ErrDuplicateEmployeeNum on duplicates.
	Create(ctx context.Context, a *model.Account) error
	// Update locks the account, changes it with change and saves it with the audit records of its events,
	// in one transaction. An unknown ID is model.ErrAccountNotFound. change gets the transaction's ctx,
	// for the changes other contexts make with the account's (ADR-023).
	Update(ctx context.Context, id value.ID, change func(context.Context, *model.Account) error) error
	// UpdateStatus is Update for a change that deactivates, reactivates or deletes the account; Update
	// refuses those. One runs at a time, and none while something with managers changes: change can
	// tell who else is active, and what it leaves without an active manager, until it is saved.
	UpdateStatus(ctx context.Context, id value.ID, change func(context.Context, *model.Account) error) error
	// List returns the accounts with a profile that match the filter, ordered by ID.
	List(ctx context.Context, f UserFilter) ([]*model.Account, error)
}

type SignInAttemptRepository interface {
	Record(ctx context.Context, a value.SignInAttempt) error
	// RecentResults returns whether the latest attempts for the address (in any case) succeeded, newest first.
	RecentResults(ctx context.Context, email string, limit int) ([]bool, error)
}

// UserFilter selects accounts that have a profile. Empty fields do not filter.
type UserFilter struct {
	IDs            []value.ID
	Email          *string
	OrganizationID *value.OrganizationID
	OnlyUnassigned bool
	ExcludeEmail   *string
	// Status nil matches every status.
	Status *value.AccountStatus
	// WithoutProfile includes accounts that have no profile yet, which lists leave out.
	WithoutProfile bool
}
