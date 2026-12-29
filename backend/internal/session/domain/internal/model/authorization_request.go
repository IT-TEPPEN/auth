package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

var (
	// ErrAuthorizationRequestNotFound: no request has the ID, it has expired, or its code was issued.
	ErrAuthorizationRequestNotFound = errors.New("認可リクエストが見つかりません")
	// ErrOpenIDScopeRequired: the OIDC routes sign people in, so openid is always asked for.
	ErrOpenIDScopeRequired = errors.New("scope に openid を含めてください")
	// ErrSignInTooOld: the sign-in is older than prompt=login or max_age allow.
	ErrSignInTooOld = errors.New("サインインし直してください")
	// ErrAuthorizationCodeInvalid: the code is unknown or expired, or was issued to another app or
	// redirect_uri, or the code_verifier does not match (RFC 6749 §5.2 invalid_grant).
	ErrAuthorizationCodeInvalid = errors.New("認可コードが正しくないか、期限が切れています")
	// ErrAuthorizationCodeReused: the code was traded before. It is refused, and nothing else is
	// stopped: the sign-in stays (ADR-010 §2).
	ErrAuthorizationCodeReused = errors.New("認可コードはもう使われました")
)

const (
	// AuthorizationRequestLifetime is how long the user has to sign in before the app must start over.
	AuthorizationRequestLifetime = 10 * time.Minute
	// AuthorizationCodeLifetime: a code is traded within a minute of being issued (ADR-010 §2).
	AuthorizationCodeLifetime = time.Minute
)

// freeScopes need no grant: they release only what OIDC signs a person in with (ADR-026 §3).
var freeScopes = []string{"openid", "profile", "email"}

// AuthorizationRequestValues are what the app asked for, each already a valid value.
type AuthorizationRequestValues struct {
	Client      value.ClientID
	RedirectURI value.RedirectURI
	// Requested are the scopes the app asked for, of every API it names; those it may use on behalf
	// of a person are delegated to it.
	// Delegated and DelegatedAPIScopes are the auth app's own and other apps' APIs'.
	Requested          value.ScopeSet
	Delegated          value.ScopeSet
	DelegatedAPIScopes value.APIScopes
	// OwnAPI: the app asks for the auth app's own API, as it does by naming no resource.
	OwnAPI bool
	// APIs are the other apps' APIs it asks for with resource (RFC 8707).
	APIs  []value.APIID
	State value.State
	Nonce value.Nonce
	// Challenge is zero if the app sent none, which only PKCEOptional allows.
	Challenge    value.CodeChallenge
	PKCEOptional bool
	// MaxAge is nil unless the app asked for a sign-in at most this old; prompt=login is zero.
	MaxAge *time.Duration
	// Interactive is false for prompt=none: the user is never shown a screen.
	Interactive bool
}

// AuthorizationRequest is an app's request to sign a person in, kept while they sign in, and then
// the authorization code issued for it (ADR-010 §2). A request issues one code.
type AuthorizationRequest struct {
	id          value.AuthorizationRequestID
	client      value.ClientID
	redirectURI value.RedirectURI
	scopes      value.ScopeSet
	apiScopes   value.APIScopes
	state       value.State
	nonce       value.Nonce
	challenge   value.CodeChallenge
	// signedInAfter is the oldest sign-in prompt=login or max_age accept; zero for any.
	signedInAfter time.Time
	interactive   bool
	createdAt     time.Time
	// refusedAt: the person refused the app on the consent screen (ADR-026 §5).
	refusedAt time.Time

	// Set when the code is issued.
	codeHash     value.AuthorizationCodeHash
	signIn       value.SignInID
	account      value.AccountID
	authTime     time.Time
	authMethod   value.SignInMethod
	codeIssuedAt time.Time
	// codeUsedAt: the code was traded for tokens.
	codeUsedAt time.Time
}

// NewAuthorizationRequest keeps the scopes the app may have and drops the others: a revoked grant
// takes data away from the app without stopping its sign-ins. offline_access is kept only for an app
// that may ask for it, which the client context puts in Delegated (ADR-027 §6).
func NewAuthorizationRequest(id value.AuthorizationRequestID, values AuthorizationRequestValues, now time.Time) (*AuthorizationRequest, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidAuthorizationRequestID
	case values.Client.IsZero():
		return nil, value.ErrInvalidClientID
	case values.RedirectURI.String() == "":
		return nil, value.ErrInvalidRedirectURI
	case values.Challenge.String() == "" && !values.PKCEOptional:
		return nil, value.ErrPKCERequired
	}
	if !values.Requested.Contains(value.OpenID) {
		return nil, ErrOpenIDScopeRequired
	}
	scopes, err := values.ownScopes()
	if err != nil {
		return nil, err
	}
	apiScopes, err := values.apiScopes()
	if err != nil {
		return nil, err
	}
	now = now.Truncate(time.Microsecond) // what the database keeps
	r := &AuthorizationRequest{
		id: id, client: values.Client, redirectURI: values.RedirectURI, scopes: scopes, apiScopes: apiScopes,
		state: values.State, nonce: values.Nonce, challenge: values.Challenge,
		interactive: values.Interactive, createdAt: now,
	}
	if values.MaxAge != nil {
		r.signedInAfter = now.Add(-*values.MaxAge)
	}
	return r, nil
}

// ownScopes: the standard scopes are the auth app's whatever API is asked for.
func (v AuthorizationRequestValues) ownScopes() (value.ScopeSet, error) {
	var kept []value.Scope
	for _, s := range v.Requested.Scopes() {
		if isFreeScope(s) || v.Delegated.Contains(s) && (v.OwnAPI || s == value.OfflineAccess) {
			kept = append(kept, s)
		}
	}
	return value.NewScopeSet(kept...)
}

// apiScopes: a standard scope is no other API's, even one that has a scope of that name.
func (v AuthorizationRequestValues) apiScopes() (value.APIScopes, error) {
	byAPI := map[value.APIID]value.ScopeSet{}
	for _, api := range v.APIs {
		var kept []value.Scope
		for _, s := range v.Requested.Scopes() {
			if !isFreeScope(s) && s != value.OfflineAccess && v.DelegatedAPIScopes.Of(api).Contains(s) {
				kept = append(kept, s)
			}
		}
		scopes, err := value.NewScopeSet(kept...)
		if err != nil {
			return value.APIScopes{}, err
		}
		byAPI[api] = scopes
	}
	return value.NewAPIScopes(byAPI), nil
}

func isFreeScope(s value.Scope) bool { return slices.Contains(freeScopes, s.String()) }

type AuthorizationRequestSnapshot struct {
	ID            value.AuthorizationRequestID
	Client        value.ClientID
	RedirectURI   value.RedirectURI
	Scopes        value.ScopeSet
	APIScopes     value.APIScopes
	State         value.State
	Nonce         value.Nonce
	Challenge     value.CodeChallenge
	SignedInAfter time.Time
	Interactive   bool
	CreatedAt     time.Time
	RefusedAt     time.Time
	CodeHash      value.AuthorizationCodeHash
	SignIn        value.SignInID
	Account       value.AccountID
	AuthTime      time.Time
	AuthMethod    value.SignInMethod
	CodeIssuedAt  time.Time
	CodeUsedAt    time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAuthorizationRequest(s AuthorizationRequestSnapshot) *AuthorizationRequest {
	return &AuthorizationRequest{
		id: s.ID, client: s.Client, redirectURI: s.RedirectURI, scopes: s.Scopes, apiScopes: s.APIScopes, state: s.State,
		nonce: s.Nonce, challenge: s.Challenge, signedInAfter: s.SignedInAfter, interactive: s.Interactive,
		createdAt: s.CreatedAt, refusedAt: s.RefusedAt, codeHash: s.CodeHash, signIn: s.SignIn, account: s.Account,
		authTime: s.AuthTime, authMethod: s.AuthMethod, codeIssuedAt: s.CodeIssuedAt, codeUsedAt: s.CodeUsedAt,
	}
}

func (r *AuthorizationRequest) ID() value.AuthorizationRequestID { return r.id }

func (r *AuthorizationRequest) Client() value.ClientID { return r.client }

func (r *AuthorizationRequest) RedirectURI() value.RedirectURI { return r.redirectURI }

// Scopes are the auth app's own that the app gets.
func (r *AuthorizationRequest) Scopes() value.ScopeSet { return r.scopes }

// APIScopes are the other apps' APIs' that the app gets.
func (r *AuthorizationRequest) APIScopes() value.APIScopes { return r.apiScopes }

func (r *AuthorizationRequest) State() value.State { return r.state }

func (r *AuthorizationRequest) Nonce() value.Nonce { return r.nonce }

func (r *AuthorizationRequest) Challenge() value.CodeChallenge { return r.challenge }

func (r *AuthorizationRequest) SignedInAfter() time.Time { return r.signedInAfter }

func (r *AuthorizationRequest) Interactive() bool { return r.interactive }

func (r *AuthorizationRequest) CreatedAt() time.Time { return r.createdAt }

func (r *AuthorizationRequest) RefusedAt() time.Time { return r.refusedAt }

func (r *AuthorizationRequest) CodeHash() value.AuthorizationCodeHash { return r.codeHash }

func (r *AuthorizationRequest) SignIn() value.SignInID { return r.signIn }

func (r *AuthorizationRequest) Account() value.AccountID { return r.account }

func (r *AuthorizationRequest) AuthTime() time.Time { return r.authTime }

func (r *AuthorizationRequest) AuthMethod() value.SignInMethod { return r.authMethod }

func (r *AuthorizationRequest) CodeIssuedAt() time.Time { return r.codeIssuedAt }

func (r *AuthorizationRequest) CodeUsedAt() time.Time { return r.codeUsedAt }

// ExpiresAt: after it, the request can no longer be completed, and the row may go.
func (r *AuthorizationRequest) ExpiresAt() time.Time {
	return r.createdAt.Add(AuthorizationRequestLifetime)
}

// IsOpen: the request can still issue its code.
func (r *AuthorizationRequest) IsOpen(now time.Time) bool {
	return r.codeIssuedAt.IsZero() && r.refusedAt.IsZero() && now.Before(r.ExpiresAt())
}

// IsRefused: the person refused the app, and the request has not expired; the app is told so.
func (r *AuthorizationRequest) IsRefused(now time.Time) bool {
	return !r.refusedAt.IsZero() && now.Before(r.ExpiresAt())
}

// Refuse closes the request without a code. It is ErrAuthorizationRequestNotFound unless IsOpen.
func (r *AuthorizationRequest) Refuse(now time.Time) error {
	if !r.IsOpen(now) {
		return ErrAuthorizationRequestNotFound
	}
	r.refusedAt = now.Truncate(time.Microsecond)
	return nil
}

// Accepts: the sign-in is recent enough for prompt=login and max_age. The caller has checked that
// it is valid.
func (r *AuthorizationRequest) Accepts(s *SignIn) bool {
	return s != nil && !s.AuthTime().Before(r.signedInAfter)
}

// IssueCode completes the request with the sign-in. It is ErrAuthorizationRequestNotFound once
// expired or completed, and ErrSignInTooOld unless Accepts.
func (r *AuthorizationRequest) IssueCode(s *SignIn, code value.AuthorizationCodeHash, now time.Time) error {
	switch {
	case !r.IsOpen(now):
		return ErrAuthorizationRequestNotFound
	case code.IsZero():
		return value.ErrInvalidAuthorizationCodeHash
	case !r.Accepts(s):
		return ErrSignInTooOld
	}
	r.codeHash, r.signIn, r.account, r.authTime, r.authMethod = code, s.ID(), s.Account(), s.AuthTime(), s.Method()
	r.codeIssuedAt = now.Truncate(time.Microsecond)
	return nil
}

// Exchange trades the code for what the person allowed: once, within AuthorizationCodeLifetime, by
// the app it was issued to, with the redirect_uri of the request and the code_verifier of its
// code_challenge. A code traded before is ErrAuthorizationCodeReused; anything else wrong is
// ErrAuthorizationCodeInvalid.
func (r *AuthorizationRequest) Exchange(client value.ClientID, redirectURI value.RedirectURI, verifier value.CodeVerifier, now time.Time) (value.AuthorizationGrant, error) {
	switch {
	case r.codeIssuedAt.IsZero():
		return value.AuthorizationGrant{}, ErrAuthorizationCodeInvalid
	case !r.codeUsedAt.IsZero():
		return value.AuthorizationGrant{}, ErrAuthorizationCodeReused
	case !now.Before(r.codeIssuedAt.Add(AuthorizationCodeLifetime)),
		client != r.client, redirectURI != r.redirectURI, !r.challenge.Verifies(verifier):
		return value.AuthorizationGrant{}, ErrAuthorizationCodeInvalid
	}
	grant, err := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
		Client: r.client, Account: r.account, SignIn: r.signIn, Scopes: r.scopes, APIScopes: r.apiScopes, Nonce: r.nonce,
		AuthTime: r.authTime, Method: r.authMethod,
	})
	if err != nil {
		return value.AuthorizationGrant{}, err
	}
	r.codeUsedAt = now.Truncate(time.Microsecond)
	return grant, nil
}
