package value

import (
	"errors"
	"time"
)

var (
	ErrInvalidAuthorizationGrant = errors.New("許可の中身が正しくありません")
	// ErrScopeNotGranted: a refresh may narrow the scopes, never widen them (RFC 6749 §6).
	ErrScopeNotGranted = errors.New("許されていないスコープです")
)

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

// Offline: the person allowed the app to act while they are away (offline_access). Its refresh token
// outlives the sign-in (ADR-027 §5, §6).
func (g AuthorizationGrant) Offline() bool { return g.scopes.Contains(OfflineAccess) }

// Refreshed is the grant as a refresh token carries it: without the nonce, which belongs to the
// sign-in that asked for it (OIDC Core §12.2).
func (g AuthorizationGrant) Refreshed() AuthorizationGrant {
	g.nonce = Nonce{}
	return g
}

// Narrowed is the grant with only scopes, which must all be in it (RFC 6749 §6). Empty scopes keep
// the grant as it is.
func (g AuthorizationGrant) Narrowed(scopes ScopeSet) (AuthorizationGrant, error) {
	if scopes.IsEmpty() {
		return g, nil
	}
	for _, scope := range scopes.Scopes() {
		if !g.scopes.Contains(scope) {
			return AuthorizationGrant{}, ErrScopeNotGranted
		}
	}
	g.scopes = scopes
	return g, nil
}
