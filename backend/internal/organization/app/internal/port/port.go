// Package port defines the ports of the organization use cases (implemented in organization/infra).
package port

import "context"

type Names struct {
	Name     string
	FullName string // names from the root down to this organization, joined by spaces; empty if it is deleted
}

type NameReader interface {
	// Names returns nil if the organization does not exist.
	Names(ctx context.Context, id int64) (*Names, error)
}
