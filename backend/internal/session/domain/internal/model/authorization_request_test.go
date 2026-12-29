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
		OwnAPI: true, Challenge: challenge, Interactive: true,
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

// scope applies to every API the app names (RFC 8707 §2); each keeps only what is delegated to the app.
func TestAuthorizationRequestKeepsAllowedScopesOfEachAPI(t *testing.T) {
	id, _ := value.NewAuthorizationRequestID("r1")
	expenses, _ := value.NewAPIID("api-expenses")
	stock, _ := value.NewAPIID("api-stock")
	notes, _ := value.NewAPIID("api-notes")
	delegated := value.NewAPIScopes(map[value.APIID]value.ScopeSet{
		expenses: scopes(t, "email items:read items:write offline_access"), stock: scopes(t, "items:read"), notes: scopes(t, "items:read"),
	})
	values := requestValues(t, "openid email items:read offline_access sites:read", "offline_access sites:read")
	values.DelegatedAPIScopes, values.OwnAPI, values.APIs = delegated, false, []value.APIID{stock, expenses, expenses}
	r, err := NewAuthorizationRequest(id, values, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Scopes().String(); got != "email offline_access openid" {
		t.Errorf("own scopes without the own API = %q", got)
	}
	got := r.APIScopes()
	if len(got.APIs()) != 2 || got.Of(expenses).String() != "items:read" || got.Of(stock).String() != "items:read" {
		t.Errorf("API scopes = %v", got)
	}

	values.OwnAPI, values.APIs = true, nil
	if r, err = NewAuthorizationRequest(id, values, time.Now()); err != nil || r.Scopes().String() != "email offline_access openid sites:read" || !r.APIScopes().IsEmpty() {
		t.Errorf("own API alone = %v %v, %v", r.Scopes(), r.APIScopes(), err)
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

func TestAuthorizationCodeIsTradedOnce(t *testing.T) {
	id, _ := value.NewAuthorizationRequestID("r1")
	now := time.Now()
	r, err := NewAuthorizationRequest(id, requestValues(t, "openid profile", ""), now)
	if err != nil {
		t.Fatal(err)
	}
	client := r.Client()
	other, _ := value.NewClientID("app-2")
	elsewhere, _ := value.NewRedirectURI("https://app.example.com/other")
	// RFC 7636 Appendix B: the verifier of the challenge in requestValues.
	verifier, err := value.NewCodeVerifier("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk")
	if err != nil {
		t.Fatal(err)
	}
	wrongVerifier, _ := value.NewCodeVerifier("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXj")
	exchange := func(c value.ClientID, uri value.RedirectURI, v value.CodeVerifier, at time.Time) error {
		_, err := r.Exchange(c, uri, v, at)
		return err
	}
	if err := exchange(client, r.RedirectURI(), verifier, now); !errors.Is(err, ErrAuthorizationCodeInvalid) {
		t.Errorf("before the code: %v", err)
	}
	signIn := signInAt(t, now.Add(-time.Hour))
	if err := r.IssueCode(signIn, codeHash, now); err != nil {
		t.Fatal(err)
	}

	for name, err := range map[string]error{
		"another app":          exchange(other, r.RedirectURI(), verifier, now),
		"another redirect_uri": exchange(client, elsewhere, verifier, now),
		"wrong code_verifier":  exchange(client, r.RedirectURI(), wrongVerifier, now),
		"no code_verifier":     exchange(client, r.RedirectURI(), value.CodeVerifier{}, now),
		"after a minute":       exchange(client, r.RedirectURI(), verifier, now.Add(AuthorizationCodeLifetime)),
	} {
		if !errors.Is(err, ErrAuthorizationCodeInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	grant, err := r.Exchange(client, r.RedirectURI(), verifier, now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if grant.Client() != client || grant.Account() != signIn.Account() || grant.SignIn() != signIn.ID() ||
		grant.Scopes().String() != "openid profile" || !grant.AuthTime().Equal(signIn.AuthTime()) || grant.Method() != value.PasswordSignIn {
		t.Errorf("grant = %+v", grant)
	}
	if r.CodeUsedAt().IsZero() {
		t.Error("the code is not marked used")
	}
	if err := exchange(client, r.RedirectURI(), verifier, now.Add(2*time.Second)); !errors.Is(err, ErrAuthorizationCodeReused) {
		t.Errorf("twice: %v", err)
	}
}

// A client of the conformance tests may leave PKCE out; a verifier for such a request is refused.
func TestAuthorizationRequestWithoutPKCE(t *testing.T) {
	id, _ := value.NewAuthorizationRequestID("r1")
	now := time.Now()
	values := requestValues(t, "openid", "")
	values.Challenge, values.PKCEOptional = value.CodeChallenge{}, true
	r, err := NewAuthorizationRequest(id, values, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.IssueCode(signInAt(t, now), codeHash, now); err != nil {
		t.Fatal(err)
	}
	verifier, _ := value.NewCodeVerifier("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk")
	if _, err := r.Exchange(r.Client(), r.RedirectURI(), verifier, now); !errors.Is(err, ErrAuthorizationCodeInvalid) {
		t.Errorf("with a verifier: %v", err)
	}
	if _, err := r.Exchange(r.Client(), r.RedirectURI(), value.CodeVerifier{}, now); err != nil {
		t.Errorf("without one: %v", err)
	}
}

func TestCodeVerifierFollowsRFC7636(t *testing.T) {
	for _, bad := range []string{"", "short", string(make([]byte, 129)), "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk+"} {
		if _, err := value.NewCodeVerifier(bad); !errors.Is(err, value.ErrInvalidCodeVerifier) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
