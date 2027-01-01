// Package value holds the value objects of the audit context. It may import only the standard library.
package value

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrUnknownActorType = errors.New("知らない操作者の種類です")
	ErrUnknownResult    = errors.New("知らない結果です")
)

// ActorType is the kind of actor an event names, as platform/audit records it.
type ActorType struct{ value string }

func ParseActorType(s string) (ActorType, error) {
	switch s {
	case "user", "system_user", "anonymous", "system":
		return ActorType{value: s}, nil
	}
	return ActorType{}, ErrUnknownActorType
}

func (t ActorType) String() string { return t.value }

// Result is how an event ended, as platform/audit records it.
type Result struct{ value string }

func ParseResult(s string) (Result, error) {
	switch s {
	case "success", "failure", "denied":
		return Result{value: s}, nil
	}
	return Result{}, ErrUnknownResult
}

func (r Result) String() string { return r.value }

// Filter selects audit events. Nil and empty fields match everything.
type Filter struct {
	// From is inclusive and To exclusive.
	From, To  *time.Time
	ActorType *ActorType
	ActorID   string
	// Action is one action ("users:create"), or every action of a resource when it ends with ":" ("users:").
	Action     string
	TargetType string
	TargetID   string
	Result     *Result
	// App is the ID of an app: the events it took part in, and those about it or what it owns.
	App string
	// BeforeID pages back from the newest: only events with a smaller ID. 0 starts at the newest.
	BeforeID int64
}

// ActionPrefix reports whether Action names a resource rather than one action.
func (f Filter) ActionPrefix() bool { return strings.HasSuffix(f.Action, ":") }
