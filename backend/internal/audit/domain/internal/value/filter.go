// Package value holds the value objects of the audit context. It may import only the standard library.
package value

import (
	"strings"
	"time"
)

// Filter selects audit events. Empty fields match everything.
type Filter struct {
	// From is inclusive and To exclusive.
	From, To  *time.Time
	ActorType string
	ActorID   string
	// Action is one action ("users:create"), or every action of a resource when it ends with ":" ("users:").
	Action     string
	TargetType string
	TargetID   string
	Result     string
	// BeforeID pages back from the newest: only events with a smaller ID. 0 starts at the newest.
	BeforeID int64
}

// ActionPrefix reports whether Action names a resource rather than one action.
func (f Filter) ActionPrefix() bool { return strings.HasSuffix(f.Action, ":") }
