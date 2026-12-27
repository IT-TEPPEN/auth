package value

import (
	"errors"
	"time"
)

var ErrInvalidAuthorizationGrant = errors.New("許可の中身が正しくありません")

// AuthorizationGrant is what a person allowed an app (RFC 6749 §1.3): who, to which app, which
// scopes, on which sign-in and how they signed in. An authorization code is traded for it, and the
// tokens are made from it.
type AuthorizationGrant struct {
	client   ClientID
	account  AccountID
	signIn   SignInID
	scopes   ScopeSet
	nonce    Nonce
	authTime time.Time
	method   SignInMethod
}

type AuthorizationGrantValues struct {
	Client  ClientID
	Account AccountID
	SignIn  SignInID
	Scopes  ScopeSet
	// Nonce goes back to the app in the ID token; it may be empty.
	Nonce    Nonce
	AuthTime time.Time
	Method   SignInMethod
}

func NewAuthorizationGrant(in AuthorizationGrantValues) (AuthorizationGrant, error) {
	if in.Client.IsZero() || in.Account.IsZero() || in.SignIn.IsZero() || in.AuthTime.IsZero() || in.Method == (SignInMethod{}) {
		return AuthorizationGrant{}, ErrInvalidAuthorizationGrant
	}
	return AuthorizationGrant{
		client: in.Client, account: in.Account, signIn: in.SignIn, scopes: in.Scopes,
		nonce: in.Nonce, authTime: in.AuthTime, method: in.Method,
	}, nil
}

func (g AuthorizationGrant) Client() ClientID     { return g.client }
func (g AuthorizationGrant) Account() AccountID   { return g.account }
func (g AuthorizationGrant) SignIn() SignInID     { return g.signIn }
func (g AuthorizationGrant) Scopes() ScopeSet     { return g.scopes }
func (g AuthorizationGrant) Nonce() Nonce         { return g.nonce }
func (g AuthorizationGrant) AuthTime() time.Time  { return g.authTime }
func (g AuthorizationGrant) Method() SignInMethod { return g.method }
