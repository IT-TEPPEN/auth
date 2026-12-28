// Package accountstatus keeps two decisions apart that each read what the other changes: account
// deactivates or deletes an account after checking that nothing is left without an active manager, and
// the contexts with managers change them after checking that an active account is left. Run at the
// same time, both checks pass and nobody active is left.
//
// Both functions take their lock for the rest of the transaction, before any row of theirs is locked:
// the holder of the other lock may be waiting for that row.
package accountstatus

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

const lock = "account-status"

// Hold keeps every account's status as it is. Holders do not wait for each other.
func Hold(ctx context.Context, db *database.DB) error { return db.LockShared(ctx, lock) }

// Claim is for the one who changes an account's status.
func Claim(ctx context.Context, db *database.DB) error { return db.Lock(ctx, lock) }
