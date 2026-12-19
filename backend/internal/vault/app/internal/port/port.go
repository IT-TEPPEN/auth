// Package port defines the ports of the vault use cases (implemented through cmd/server by the group
// context).
package port

import "context"

// GroupRole is how a person is in a group (ADR-022 §3).
type GroupRole int

const (
	NotInGroup GroupRole = iota
	Member
	// Manager is a member who manages the group.
	Manager
)

// GroupPort reads the group context: vault does not keep who is in which group (ADR-016 §1).
type GroupPort interface {
	// RoleOf tells how the account is in the group. found is false if the group does not exist.
	RoleOf(ctx context.Context, groupID string, accountID int64) (role GroupRole, found bool, err error)
	// GroupsOf returns the groups the account is a member of, managers included.
	GroupsOf(ctx context.Context, accountID int64) ([]string, error)
}
