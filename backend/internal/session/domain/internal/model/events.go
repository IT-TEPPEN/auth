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

// SigningKeyCreated: the server added a key the ring was missing; no person made it.
type SigningKeyCreated struct {
	Key SigningKey
}

// SigningKeyRevoked: an administrator revoked Key, which was in state Before. Promoted is the next
// key that signs in its place, if Key was signing and a next key was waiting.
type SigningKeyRevoked struct {
	By       value.AccountID
	Key      SigningKey
	Before   value.KeyState
	Promoted *SigningKey
}

// SigningKeysRotated: an administrator made the next key Signing now. Previous is the key that
// signed until now, if any; it verifies only from now on.
type SigningKeysRotated struct {
	By       value.AccountID
	Previous *SigningKey
	Signing  SigningKey
}

func (SignedOut) sessionEvent()             {}
func (RefreshSessionRemoved) sessionEvent() {}
func (SigningKeyCreated) sessionEvent()     {}
func (SigningKeyRevoked) sessionEvent()     {}
func (SigningKeysRotated) sessionEvent()    {}
