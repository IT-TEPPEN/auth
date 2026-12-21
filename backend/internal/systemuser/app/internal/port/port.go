// Package port defines the ports of the system user use cases (implemented through cmd/server by
// the account and client contexts).
package port

import "context"

// AccountStatusPort reads the account context.
type AccountStatusPort interface {
	// IsActive reports whether the account exists and is not deactivated (ADR-013). A locked account is active.
	IsActive(ctx context.Context, accountID int64) (bool, error)
}

// AppPort reads the client context.
type AppPort interface {
	// Find returns the app's name, its owners and whether an administrator approved it (ADR-026 §8).
	// found is false if there is no such app.
	Find(ctx context.Context, appID string) (app App, found bool, err error)
}

// App is what the system users need to know of an app.
type App struct {
	Name     string
	Owners   []int64
	Approved bool
}
