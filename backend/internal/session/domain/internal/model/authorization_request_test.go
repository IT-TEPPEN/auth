package model

import (
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func scopes(t *testing.T, claim string) value.ScopeSet {
	t.Helper()
	s, err := value.ParseScopeSet(claim)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func requestValues(t *testing.T, requested, delegated string) AuthorizationRequestValues {
	t.Helper()
	client, _ := value.NewClientID("app-1")
	uri, _ := value.NewRedirectURI("https://app.example.com/cb")
	challenge, err := value.NewCodeChallenge("E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM", "S256")
	if err != nil {
		t.Fatal(err)
	}
	return AuthorizationRequestValues{
		Client: client, RedirectURI: uri, Requested: scopes(t, requested), Delegated: scopes(t, delegated),
		Challenge: challenge, Interactive: true,
	}
}

func signInAt(t *testing.T, at time.Time) *SignIn {
	t.Helper()
	id, _ := value.NewSignInID("s1")
	account, _ := value.NewAccountID(7)
	hash, _ := value.NewSignInKeyHash("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	s, err := NewSignIn(id, account, hash, value.PasswordSignIn, at)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var codeHash, _ = value.NewAuthorizationCodeHash("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")

func TestAuthorizationRequestKeepsAllowedScopes(t *testing.T) {
	id, _ := value.NewAuthorizationRequestID("r1")
	now := time.Now()
	r, err := NewAuthorizationRequest(id, requestValues(t, "openid profile email users:read sites:read offline_access phone", "sites:read"), now)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Scopes().String(); got != "email openid profile sites:read" {
		t.Errorf("scopes = %q", got)
	}
	if _, err := NewAuthorizationRequest(id, requestValues(t, "profile", ""), now); !errors.Is(err, ErrOpenIDScopeRequired) {
		t.Errorf("without openid: %v", err)
	}
	values := requestValues(t, "openid", "")
	values.Challenge = value.CodeChallenge{}
	if _, err := NewAuthorizationRequest(id, values, now); !errors.Is(err, value.ErrPKCERequired) {
		t.Errorf("without PKCE: %v", err)
	}
	if _, err := value.NewCodeChallenge("E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM", "plain"); !errors.Is(err, value.ErrPKCERequired) {
		t.Errorf("plain: %v", err)
	}
}

func TestAuthorizationRequestIssuesOneCode(t *testing.T) {
	id, _ := value.NewAuthorizationRequestID("r1")
	now := time.Now()
	r, err := NewAuthorizationRequest(id, requestValues(t, "openid", ""), now)
	if err != nil {
		t.Fatal(err)
	}
	old := signInAt(t, now.Add(-29*24*time.Hour))
	if !r.Accepts(old) {
		t.Error("without max_age any sign-in is accepted")
	}
	if err := r.IssueCode(old, codeHash, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if r.Account().Int64() != 7 || r.SignIn().String() != "s1" || !r.AuthTime().Equal(old.AuthTime()) {
		t.Errorf("code issued for %v %v %v", r.Account(), r.SignIn(), r.AuthTime())
	}
	if err := r.IssueCode(old, codeHash, now.Add(2*time.Second)); !errors.Is(err, ErrAuthorizationRequestNotFound) {
		t.Errorf("second code: %v", err)
	}

	late, _ := NewAuthorizationRequest(id, requestValues(t, "openid", ""), now)
	if err := late.IssueCode(old, codeHash, now.Add(AuthorizationRequestLifetime)); !errors.Is(err, ErrAuthorizationRequestNotFound) {
		t.Errorf("after the lifetime: %v", err)
	}
}

func TestAuthorizationRequestWantsARecentSignIn(t *testing.T) {
	id, _ := value.NewAuthorizationRequestID("r1")
	now := time.Now()

	login := requestValues(t, "openid", "")
	zero := time.Duration(0) // prompt=login
	login.MaxAge = &zero
	r, _ := NewAuthorizationRequest(id, login, now)
	if r.Accepts(signInAt(t, now.Add(-time.Second))) {
		t.Error("prompt=login accepted a sign-in from before the request")
	}
	if err := r.IssueCode(signInAt(t, now.Add(-time.Second)), codeHash, now); !errors.Is(err, ErrSignInTooOld) {
		t.Errorf("old sign-in: %v", err)
	}
	// The user takes a while on the sign-in screen: still accepted.
	if err := r.IssueCode(signInAt(t, now.Add(5*time.Minute)), codeHash, now.Add(5*time.Minute)); err != nil {
		t.Errorf("new sign-in: %v", err)
	}

	maxAge := requestValues(t, "openid", "")
	hour := time.Hour
	maxAge.MaxAge = &hour
	r, _ = NewAuthorizationRequest(id, maxAge, now)
	if !r.Accepts(signInAt(t, now.Add(-59*time.Minute))) || r.Accepts(signInAt(t, now.Add(-61*time.Minute))) {
		t.Error("max_age=3600")
	}
}

func TestRefusedAuthorizationRequestIssuesNoCode(t *testing.T) {
	id, _ := value.NewAuthorizationRequestID("r1")
	now := time.Now()
	r, err := NewAuthorizationRequest(id, requestValues(t, "openid", ""), now)
	if err != nil {
		t.Fatal(err)
	}
	if r.IsRefused(now) {
		t.Fatal("a new request is not refused")
	}
	if err := r.Refuse(now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if r.IsOpen(now) || !r.IsRefused(now) {
		t.Errorf("open = %v, refused = %v", r.IsOpen(now), r.IsRefused(now))
	}
	if err := r.IssueCode(signInAt(t, now), codeHash, now.Add(2*time.Second)); !errors.Is(err, ErrAuthorizationRequestNotFound) {
		t.Errorf("code after refusing: %v", err)
	}
	if err := r.Refuse(now.Add(2 * time.Second)); !errors.Is(err, ErrAuthorizationRequestNotFound) {
		t.Errorf("refused twice: %v", err)
	}
	if r.IsRefused(now.Add(AuthorizationRequestLifetime)) {
		t.Error("a refusal ends with the request")
	}

	issued, _ := NewAuthorizationRequest(id, requestValues(t, "openid", ""), now)
	if err := issued.IssueCode(signInAt(t, now), codeHash, now); err != nil {
		t.Fatal(err)
	}
	if err := issued.Refuse(now); !errors.Is(err, ErrAuthorizationRequestNotFound) {
		t.Errorf("refused after the code: %v", err)
	}
}
