// Package model holds the audit context's models. It may import only value.
package model

import "time"

// Entry is an audit event as stored. Events are only appended, so it has no behavior.
type Entry struct {
	ID         int64
	OccurredAt time.Time
	ActorType  string
	ActorID    string // empty for anonymous and system
	Action     string
	TargetType string // empty when the action has no target
	TargetID   string
	Result     string
	Reason     string
	IP         string
	UserAgent  string
	RequestID  string
	TraceID    string
	Details    map[string]any
}
