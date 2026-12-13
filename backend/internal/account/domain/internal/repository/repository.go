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
	// Save writes a without recording anything in the audit log.
	Save(ctx context.Context, a *model.Account) error
	// Update locks the account, changes it with change and saves it with the audit records of its events,
	// in one transaction. An unknown ID is model.ErrAccountNotFound.
	Update(ctx context.Context, id value.ID, change func(*model.Account) error) error
	// List returns the accounts with a profile that match the filter, ordered by ID.
	List(ctx context.Context, f UserFilter) ([]*model.Account, error)
}

type SignInAttemptRepository interface {
	Record(ctx context.Context, a value.SignInAttempt) error
	// RecentResults returns whether the latest attempts for the address (in any case) succeeded, newest first.
	RecentResults(ctx context.Context, email string, limit int) ([]bool, error)
}

// PasswordTokenRepository writes the links of accounts created or deleted outside Update. The links
// are read and written with the account (AccountRepository).
type PasswordTokenRepository interface {
	Save(ctx context.Context, account value.ID, t model.PasswordToken) error
	DeleteAll(ctx context.Context, account value.ID) error
}

// VerificationCodeRepository deletes the code of a deleted account. The code is read and written
// with the account (AccountRepository).
type VerificationCodeRepository interface {
	Delete(ctx context.Context, account value.ID) error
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
