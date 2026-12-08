// Package principal defines who makes a request: a user, a system user or someone not signed in
// (ADR-019). The session middleware sets it; handlers pass it to the use cases, which check
// permissions with it and name it in the audit log. It does no I/O, so app may import it (ADR-007).
//
// The fields are unexported and read through methods, so that later fields (scopes in track A,
// the acting party "act" in tracks C and E) do not change the callers.
package principal

import (
	"fmt"
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

type kind int

// The zero value is anonymous, so that a Principal nobody set never grants anything.
const (
	anonymous kind = iota
	user
	systemUser
)

type Principal struct {
	kind kind
	// id is the user's account ID in decimal or the system user's ID; empty when anonymous.
	id        string
	accountID int64
	// admin is taken from the access token for now; design-concerns 4 decides whether to read the database.
	admin bool
}

// Anonymous is someone not signed in.
var Anonymous = Principal{}

// User fails for an account ID below 1: a token without a user ID must not become a user.
func User(accountID int64, admin bool) (Principal, error) {
	if accountID < 1 {
		return Principal{}, fmt.Errorf("principal: invalid account ID %d", accountID)
	}
	return Principal{kind: user, id: strconv.FormatInt(accountID, 10), accountID: accountID, admin: admin}, nil
}

// SystemUser takes the system user's ID as issued ("sysuser-..."); the systemuser context checks its form.
func SystemUser(id string) (Principal, error) {
	if id == "" {
		return Principal{}, fmt.Errorf("principal: empty system user ID")
	}
	return Principal{kind: systemUser, id: id}, nil
}

func (p Principal) IsUser() bool       { return p.kind == user }
func (p Principal) IsSystemUser() bool { return p.kind == systemUser }
func (p Principal) IsAnonymous() bool  { return p.kind == anonymous }

// AccountID is 0 unless p is a user. Use cases that need a user turn 0 into their own error.
func (p Principal) AccountID() int64 { return p.accountID }

// IsAdmin is false unless p is a user who is an administrator.
func (p Principal) IsAdmin() bool { return p.kind == user && p.admin }

// Type is the actor type of the audit log and the log lines ("user", "system_user", "anonymous").
func (p Principal) Type() string { return string(p.Audit().Type) }

// ID is empty when anonymous.
func (p Principal) ID() string { return p.id }

func (p Principal) Audit() audit.Actor {
	switch p.kind {
	case user:
		return audit.Actor{Type: audit.User, ID: p.id}
	case systemUser:
		return audit.Actor{Type: audit.SystemUser, ID: p.id}
	default:
		return audit.AnonymousActor
	}
}
