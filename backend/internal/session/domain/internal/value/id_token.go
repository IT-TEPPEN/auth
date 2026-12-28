package value

import (
	"errors"
	"time"
)

var ErrInvalidIDToken = errors.New("ID トークンの中身が正しくありません")

// IDToken says who signed in to an app (OIDC Core §2, ADR-028 §1). Like StandardAccessToken, it
// never changes after issue and is not stored. NewUserTokens makes it.
type IDToken struct {
	grant     AuthorizationGrant
	person    Subject
	issuedAt  time.Time
	expiresAt time.Time
}

func (t IDToken) Person() Subject      { return t.person }
func (t IDToken) Client() ClientID     { return t.grant.client }
func (t IDToken) Scopes() ScopeSet     { return t.grant.scopes }
func (t IDToken) Nonce() Nonce         { return t.grant.nonce }
func (t IDToken) AuthTime() time.Time  { return t.grant.authTime }
func (t IDToken) Method() SignInMethod { return t.grant.method }
func (t IDToken) IssuedAt() time.Time  { return t.issuedAt }
func (t IDToken) ExpiresAt() time.Time { return t.expiresAt }
func (t IDToken) IsZero() bool         { return t.grant.client.IsZero() }

// IDTokenHint is what a verified id_token_hint says: an ID token this server gave the client for the
// person, maybe expired (RP-Initiated Logout §2).
type IDTokenHint struct {
	person AccountID
	client ClientID
}

func NewIDTokenHint(person AccountID, client ClientID) (IDTokenHint, error) {
	if person.IsZero() || client.IsZero() {
		return IDTokenHint{}, ErrInvalidIDToken
	}
	return IDTokenHint{person: person, client: client}, nil
}

func (h IDTokenHint) Person() AccountID { return h.person }
func (h IDTokenHint) Client() ClientID  { return h.client }
