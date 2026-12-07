// Package port defines the ports of the system user use cases (implemented in platform/database,
// the audit context and, through cmd/server, the account context).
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

// Accounts reads the account context.
type Accounts interface {
	// IsActive reports whether the account exists and is not deactivated (ADR-013). A locked account is active.
	IsActive(ctx context.Context, accountID int64) (bool, error)
}
