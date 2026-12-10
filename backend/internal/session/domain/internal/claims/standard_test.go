package claims

import (
	"errors"
	"reflect"
	"testing"
)

func TestStandardAccessClaims(t *testing.T) {
	got, err := StandardAccessClaims(StandardAccessInput{
		Subject: "123", ClientID: "app-a", Audience: "https://api.example", Scopes: []string{"users:read", "sites:read"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"sub": "123", "client_id": "app-a", "aud": "https://api.example", "scope": "users:read sites:read"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	// No attribute of the user, and none of the legacy claims (ADR-020 §3).
	for _, legacy := range []string{"id", "email", "is_admin", "user_type", "token_type"} {
		if _, ok := got[legacy]; ok {
			t.Errorf("has %s", legacy)
		}
	}
}

func TestStandardAccessClaimsWithoutScopes(t *testing.T) {
	got, err := StandardAccessClaims(StandardAccessInput{Subject: "sysuser-abc", ClientID: "sysuser-abc", Audience: "https://api.example"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["scope"]; ok {
		t.Errorf("got %v", got)
	}
}

func TestStandardAccessClaimsRejects(t *testing.T) {
	ok := StandardAccessInput{Subject: "123", ClientID: "app-a", Audience: "https://api.example"}
	for name, in := range map[string]StandardAccessInput{
		"no sub":         {ClientID: ok.ClientID, Audience: ok.Audience},
		"no client_id":   {Subject: ok.Subject, Audience: ok.Audience},
		"no aud":         {Subject: ok.Subject, ClientID: ok.ClientID},
		"blank scope":    {Subject: ok.Subject, ClientID: ok.ClientID, Audience: ok.Audience, Scopes: []string{""}},
		"space in scope": {Subject: ok.Subject, ClientID: ok.ClientID, Audience: ok.Audience, Scopes: []string{"users read"}},
		"quote in scope": {Subject: ok.Subject, ClientID: ok.ClientID, Audience: ok.Audience, Scopes: []string{`users"read`}},
		"repeated scope": {Subject: ok.Subject, ClientID: ok.ClientID, Audience: ok.Audience, Scopes: []string{"a", "a"}},
	} {
		if _, err := StandardAccessClaims(in); !errors.Is(err, ErrInvalidStandardAccess) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestParseStandardAccessClaims(t *testing.T) {
	// As decoded from JSON: aud may be an array.
	got, ok := ParseStandardAccessClaims(map[string]any{
		"sub": "123", "client_id": "app-a", "aud": []any{"https://api.example", "https://other"}, "scope": "users:read sites:read", "jti": "j1",
	})
	if !ok {
		t.Fatal("not parsed")
	}
	want := StandardAccess{Subject: "123", ClientID: "app-a", Audiences: []string{"https://api.example", "https://other"},
		Scopes: []string{"users:read", "sites:read"}, JWTID: "j1"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if !got.HasScope("users:read") || got.HasScope("users") {
		t.Error("HasScope")
	}
}

func TestParseStandardAccessClaimsRejects(t *testing.T) {
	full := func() map[string]any {
		return map[string]any{"sub": "123", "client_id": "app-a", "aud": "https://api.example", "jti": "j1"}
	}
	for name, change := range map[string]func(map[string]any){
		"no sub":           func(c map[string]any) { delete(c, "sub") },
		"no client_id":     func(c map[string]any) { delete(c, "client_id") },
		"no jti":           func(c map[string]any) { delete(c, "jti") },
		"no aud":           func(c map[string]any) { delete(c, "aud") },
		"empty aud array":  func(c map[string]any) { c["aud"] = []any{} },
		"number in aud":    func(c map[string]any) { c["aud"] = []any{"https://api.example", 1.0} },
		"scope not string": func(c map[string]any) { c["scope"] = []any{"users:read"} },
		// A legacy user token has id, not sub and client_id.
		"legacy user token": func(c map[string]any) { delete(c, "sub"); delete(c, "client_id"); c["id"] = 7.0 },
	} {
		c := full()
		change(c)
		if _, ok := ParseStandardAccessClaims(c); ok {
			t.Errorf("%s: parsed", name)
		}
	}
}
