// Package audit defines the audit log's event (ADR-012). A use case records what it does through its
// context's own port, a repository records the changes it stores with a Recorder; the audit context
// writes them. This package does no I/O, so app may import it (ADR-007).
package audit

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

type ActorType string

const (
	User       ActorType = "user"
	SystemUser ActorType = "system_user"
	// Anonymous is someone not signed in, e.g. a failed sign-in.
	Anonymous ActorType = "anonymous"
	// System is the server itself, e.g. locking an account after repeated failures.
	System ActorType = "system"
)

type Actor struct {
	Type ActorType
	// ID is empty for Anonymous and System.
	ID string
}

func UserActor(accountID int64) Actor {
	return Actor{Type: User, ID: strconv.FormatInt(accountID, 10)}
}

var (
	AnonymousActor = Actor{Type: Anonymous}
	SystemActor    = Actor{Type: System}
)

// Target is what the action was done to. Type is the resource of the action ("users", "sessions").
type Target struct {
	Type string
	ID   string
}

type Result string

const (
	Success Result = "success"
	// Failure is an attempt that did not succeed, e.g. a wrong password.
	Failure Result = "failure"
	// Denied is an operation refused for lack of permission.
	Denied Result = "denied"
)

type Event struct {
	Actor Actor
	// Action is "<resource>:<verb>" in snake_case, named like the API scopes (users:read), e.g.
	// auth:sign_in, users:lock, sessions:delete.
	Action string
	// Target is nil when the action has none.
	Target *Target
	Result Result
	// Reason is a fixed snake_case code for a Failure or a Denied, e.g. incorrect_password.
	Reason string
	// Details are the fields chosen for the action: changed values as {"before": {...}, "after": {...}},
	// or what identifies a target that does not exist. Never a secret: secret types marshal as
	// [REDACTED], but do not rely on it.
	Details map[string]any
}

var (
	actionPattern = regexp.MustCompile(`^[a-z][a-z_]*:[a-z][a-z_]*$`)
	reasonPattern = regexp.MustCompile(`^[a-z][a-z_]*$`)
)

func (e Event) Validate() error {
	var errs []error
	switch e.Actor.Type {
	case User, SystemUser:
		if e.Actor.ID == "" {
			errs = append(errs, fmt.Errorf("actor %s has no ID", e.Actor.Type))
		}
	case Anonymous, System:
		if e.Actor.ID != "" {
			errs = append(errs, fmt.Errorf("actor %s has an ID", e.Actor.Type))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown actor type %q", e.Actor.Type))
	}
	if !actionPattern.MatchString(e.Action) {
		errs = append(errs, fmt.Errorf("action %q is not <resource>:<verb>", e.Action))
	}
	if e.Target != nil && (e.Target.Type == "" || e.Target.ID == "") {
		errs = append(errs, errors.New("target lacks a type or an ID"))
	}
	switch e.Result {
	case Success:
		if e.Reason != "" {
			errs = append(errs, errors.New("a success has a reason"))
		}
	case Failure, Denied:
		if !reasonPattern.MatchString(e.Reason) {
			errs = append(errs, fmt.Errorf("reason %q is not a snake_case code", e.Reason))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown result %q", e.Result))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("invalid audit event %s: %w", e.Action, err)
	}
	return nil
}

// ReasonNotAllowed is the reason of every Denied event: the actor may not do the action.
const ReasonNotAllowed = "not_allowed"

// Denial is an operation refused for lack of permission. Use cases return it around their error
// (Deny); the shared error-to-HTTP mapping records it as Denied when it answers 403, so use cases
// do not record refusals themselves (ADR-012).
type Denial struct {
	Err    error
	Action string
	// Target is nil when the refused action has none, or the target is not known yet.
	Target *Target
	// Details identify what the action was asked for, as in Event.Details.
	Details map[string]any
}

func Deny(err error, action string, target *Target) error {
	return &Denial{Err: err, Action: action, Target: target}
}

// DenyWith is Deny with details, e.g. the system user of an access key not issued yet.
func DenyWith(err error, action string, target *Target, details map[string]any) error {
	return &Denial{Err: err, Action: action, Target: target, Details: details}
}

func (d *Denial) Error() string { return d.Err.Error() }
func (d *Denial) Unwrap() error { return d.Err }

// Event is the Denied event of actor.
func (d *Denial) Event(actor Actor) Event {
	return Event{Actor: actor, Action: d.Action, Target: d.Target, Result: Denied, Reason: ReasonNotAllowed, Details: d.Details}
}
