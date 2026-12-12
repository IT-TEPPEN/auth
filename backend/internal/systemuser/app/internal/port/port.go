// Package port defines the ports of the system user use cases (implemented through cmd/server by
// the account context).
package port

import "context"

// AccountStatusPort reads the account context.
type AccountStatusPort interface {
	// IsActive reports whether the account exists and is not deactivated (ADR-013). A locked account is active.
	IsActive(ctx context.Context, accountID int64) (bool, error)
}
