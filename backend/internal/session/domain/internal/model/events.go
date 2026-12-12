package model

import "github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"

// Event is a change to a refresh session.
type Event interface{ refreshSessionEvent() }

// SignedOut: the session's owner signed out with its refresh token.
type SignedOut struct {
	Session value.RefreshSessionID
}

// RefreshSessionRemoved: the owner deleted the session from the session list.
type RefreshSessionRemoved struct {
	By      value.AccountID
	Session value.RefreshSessionID
}

func (SignedOut) refreshSessionEvent()             {}
func (RefreshSessionRemoved) refreshSessionEvent() {}
