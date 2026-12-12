package model

import "github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"

// Event is a change to a refresh session or a key ring.
type Event interface{ sessionEvent() }

// SignedOut: the session's owner signed out with its refresh token.
type SignedOut struct {
	Session value.RefreshSessionID
}

// RefreshSessionRemoved: the owner deleted the session from the session list.
type RefreshSessionRemoved struct {
	By      value.AccountID
	Session value.RefreshSessionID
}

// SigningKeyCreated: the server added a key on schedule; no person made it.
type SigningKeyCreated struct {
	Key SigningKey
}

func (SignedOut) sessionEvent()             {}
func (RefreshSessionRemoved) sessionEvent() {}
func (SigningKeyCreated) sessionEvent()     {}
