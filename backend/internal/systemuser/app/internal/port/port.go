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

// APIPort reads the client context.
type APIPort interface {
	// ScopesForSystemUsers returns the scopes the app may use for its system users now: those of its
	// grants for system users that are in effect (ADR-026 §4・§8).
	ScopesForSystemUsers(ctx context.Context, appID string) ([]APIScope, error)
	// Names returns the name of every API, by ID.
	Names(ctx context.Context) (map[string]string, error)
}

// APIScope is a scope of an API that an app may use.
type APIScope struct {
	APIID       string
	APIName     string
	Scope       string
	Description string
}
