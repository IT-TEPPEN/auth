package teppenauth

import (
	"context"
	"time"
)

// SessionStore is where the app keeps who is signed in: texts, which are secrets, by key. Every process
// of the app uses the same place.
type SessionStore interface {
	Read(ctx context.Context, key string) (value string, found bool, err error)
	// Add: after expiresAt the app may delete it.
	Add(ctx context.Context, key, value string, expiresAt time.Time) error
	// Replace is atomic: it writes newValue only where the value is still oldValue, and tells whether it did.
	Replace(ctx context.Context, key, oldValue, newValue string) (replaced bool, err error)
	Delete(ctx context.Context, key string) error
}
