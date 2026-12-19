// Package port defines the ports of the group use cases (implemented through cmd/server by the
// account, systemuser and vault contexts).
package port

import "context"

// AccountStatusPort reads the account context.
type AccountStatusPort interface {
	// IsActive reports whether the account exists and is not deactivated (ADR-013). A locked account is active.
	IsActive(ctx context.Context, accountID int64) (bool, error)
}

// SystemUserPort reads the systemuser context.
type SystemUserPort interface {
	// ManagersOf returns the accounts that manage the system user (ADR-013). found is false if the
	// system user does not exist or is deleted.
	ManagersOf(ctx context.Context, systemUserID string) (managers []int64, found bool, err error)
}

// SecretItemsPort reads the vault context.
type SecretItemsPort interface {
	// HasItems reports whether the group owns secret items or is shared some (ADR-016 §4, §7).
	HasItems(ctx context.Context, groupID string) (bool, error)
}
