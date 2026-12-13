// Package port defines the ports of the audit use cases (implemented in audit/infra and, for
// users, in cmd/server).
package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// AuditLogPort records an event (ADR-012): exporting the audit log is recorded too.
type AuditLogPort interface {
	Record(ctx context.Context, e audit.Event) error
}

// User is how the screen shows a user that an event names, read from the account context.
type User struct {
	Email string
	Name  string // empty until the user registers a profile
}

type UserDirectoryPort interface {
	// Users returns the users by ID, deactivated ones included; unknown IDs are left out.
	Users(ctx context.Context, ids []int64) (map[int64]User, error)
}
