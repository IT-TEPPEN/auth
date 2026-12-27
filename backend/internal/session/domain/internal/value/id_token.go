package value

import (
	"errors"
	"time"
)

var ErrInvalidIDToken = errors.New("ID トークンの中身が正しくありません")

// IDToken says who signed in to an app (OIDC Core §2, ADR-028 §1). Like StandardAccessToken, it
// never changes after issue and is not stored.
type IDToken struct {
	person    Subject
	client    ClientID
	scopes    ScopeSet
	nonce     Nonce
	authTime  time.Time
	method    SignInMethod
	issuedAt  time.Time
	expiresAt time.Time
}

type IDTokenValues struct {
	Person Subject
	Client ClientID
	// Scopes decide which of the person's claims are in the token.
	Scopes   ScopeSet
	Nonce    Nonce
	AuthTime time.Time
	Method   SignInMethod
	IssuedAt time.Time
	// Lifetime is the access token's: an ID token is used at sign-in and not kept longer.
	Lifetime AccessTokenLifetime
}

// NewIDToken keeps the times to the second, as the claims are.
func NewIDToken(in IDTokenValues) (IDToken, error) {
	if in.Person.AccountID.IsZero() || in.Client.IsZero() || in.AuthTime.IsZero() || in.Method == (SignInMethod{}) ||
		in.IssuedAt.IsZero() || in.Lifetime.IsZero() {
		return IDToken{}, ErrInvalidIDToken
	}
	issuedAt := in.IssuedAt.Truncate(time.Second).UTC()
	return IDToken{
		person: in.Person, client: in.Client, scopes: in.Scopes, nonce: in.Nonce,
		authTime: in.AuthTime.Truncate(time.Second).UTC(), method: in.Method,
		issuedAt: issuedAt, expiresAt: issuedAt.Add(in.Lifetime.Duration()),
	}, nil
}

func (t IDToken) Person() Subject      { return t.person }
func (t IDToken) Client() ClientID     { return t.client }
func (t IDToken) Scopes() ScopeSet     { return t.scopes }
func (t IDToken) Nonce() Nonce         { return t.nonce }
func (t IDToken) AuthTime() time.Time  { return t.authTime }
func (t IDToken) Method() SignInMethod { return t.method }
func (t IDToken) IssuedAt() time.Time  { return t.issuedAt }
func (t IDToken) ExpiresAt() time.Time { return t.expiresAt }
func (t IDToken) IsZero() bool         { return t.client.IsZero() }
