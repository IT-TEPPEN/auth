package value

import (
	"errors"
	"testing"
	"time"
)

type tokenParts struct {
	user     TokenSubject
	client   ClientID
	audience ResourceAudience
	scopes   ScopeSet
	id       TokenID
	lifetime AccessTokenLifetime
}

func newTokenParts(t *testing.T) tokenParts {
	t.Helper()
	account, _ := NewAccountID(123)
	user, _ := UserSubject(account)
	client, _ := NewClientID("app-a")
	audience, _ := NewResourceAudience("https://api.example.internal")
	scopes, _ := ParseScopeSet("users:read")
	id, _ := NewTokenID("j1")
	lifetime, _ := NewAccessTokenLifetime(10 * time.Minute)
	return tokenParts{user: user, client: client, audience: audience, scopes: scopes, id: id, lifetime: lifetime}
}

func (p tokenParts) input(issuedAt time.Time) StandardAccessTokenClaims {
	return StandardAccessTokenClaims{
		Subject: p.user, Client: p.client, Audience: p.audience, Scopes: p.scopes, ID: p.id,
		IssuedAt: issuedAt, Lifetime: p.lifetime,
	}
}

func TestNewStandardAccessToken(t *testing.T) {
	p := newTokenParts(t)
	issuedAt := time.Date(2026, 12, 10, 9, 0, 0, 500_000_000, time.FixedZone("JST", 9*3600))
	tok, err := NewStandardAccessToken(p.input(issuedAt))
	if err != nil {
		t.Fatal(err)
	}
	// iat and exp are whole seconds, so the times are kept to the second.
	wantIssued := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	if !tok.IssuedAt().Equal(wantIssued) || !tok.ExpiresAt().Equal(wantIssued.Add(10*time.Minute)) {
		t.Errorf("times = %v, %v", tok.IssuedAt(), tok.ExpiresAt())
	}
	if tok.Subject() != p.user || tok.Client() != p.client || tok.Audience() != p.audience || tok.JWTID() != p.id {
		t.Errorf("tok = %+v", tok)
	}
	read, _ := NewScope("users:read")
	write, _ := NewScope("users:write")
	if !tok.HasScope(read) || tok.HasScope(write) {
		t.Error("HasScope")
	}
	// Read back from the same parts, it is the same value.
	again, _ := NewStandardAccessToken(p.input(issuedAt))
	if again != tok {
		t.Error("not comparable as a value")
	}
}

func TestNewStandardAccessTokenForAClient(t *testing.T) {
	p := newTokenParts(t)
	self, _ := ClientSubject(p.client)
	in := p.input(time.Now())
	in.Subject = self
	if _, err := NewStandardAccessToken(in); err != nil {
		t.Errorf("client as its own subject: %v", err)
	}
	// Another client as the subject would be read back as a user: refused.
	other, _ := NewClientID("app-b")
	otherSubject, _ := ClientSubject(other)
	in.Subject = otherSubject
	if _, err := NewStandardAccessToken(in); !errors.Is(err, ErrInvalidStandardAccessToken) {
		t.Errorf("another client as the subject: err = %v", err)
	}
}

func TestNewStandardAccessTokenRequires(t *testing.T) {
	p := newTokenParts(t)
	for name, change := range map[string]func(*StandardAccessTokenClaims){
		"subject":   func(in *StandardAccessTokenClaims) { in.Subject = TokenSubject{} },
		"client":    func(in *StandardAccessTokenClaims) { in.Client = ClientID{} },
		"audience":  func(in *StandardAccessTokenClaims) { in.Audience = ResourceAudience{} },
		"id":        func(in *StandardAccessTokenClaims) { in.ID = TokenID{} },
		"issued at": func(in *StandardAccessTokenClaims) { in.IssuedAt = time.Time{} },
		"lifetime":  func(in *StandardAccessTokenClaims) { in.Lifetime = AccessTokenLifetime{} },
	} {
		in := p.input(time.Now())
		change(&in)
		if _, err := NewStandardAccessToken(in); !errors.Is(err, ErrInvalidStandardAccessToken) {
			t.Errorf("no %s: err = %v", name, err)
		}
	}
	// Scopes may be empty.
	in := p.input(time.Now())
	in.Scopes = ScopeSet{}
	if _, err := NewStandardAccessToken(in); err != nil {
		t.Errorf("no scopes: %v", err)
	}
}
