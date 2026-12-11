// Package port defines the ports of the system user use cases (implemented in platform/database,
// the audit context and, through cmd/server, the account context).
package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

type TransactorPort interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// AuditLogPort records an event in the transaction in ctx, if any (ADR-012).
type AuditLogPort interface {
	Record(ctx context.Context, event audit.Event) error
}

// AccountStatusPort reads the account context.
type AccountStatusPort interface {
	// IsActive reports whether the account exists and is not deactivated (ADR-013). A locked account is active.
	IsActive(ctx context.Context, accountID int64) (bool, error)
}
