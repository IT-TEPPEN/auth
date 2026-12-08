package principal_test

import (
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

func TestUser(t *testing.T) {
	p, err := principal.User(7, true)
	if err != nil {
		t.Fatal(err)
	}
	if !p.IsUser() || p.IsSystemUser() || p.IsAnonymous() {
		t.Errorf("kind: %+v", p)
	}
	if p.AccountID() != 7 || !p.IsAdmin() || p.ID() != "7" || p.Type() != "user" {
		t.Errorf("got %d %v %q %q", p.AccountID(), p.IsAdmin(), p.ID(), p.Type())
	}
	if got, want := p.Audit(), (audit.Actor{Type: audit.User, ID: "7"}); got != want {
		t.Errorf("Audit() = %+v, want %+v", got, want)
	}
}

func TestUserRejectsMissingAccountID(t *testing.T) {
	for _, id := range []int64{0, -1} {
		if _, err := principal.User(id, false); err == nil {
			t.Errorf("User(%d) succeeded", id)
		}
	}
}

func TestSystemUser(t *testing.T) {
	p, err := principal.SystemUser("sysuser-abc")
	if err != nil {
		t.Fatal(err)
	}
	if !p.IsSystemUser() || p.IsUser() || p.IsAnonymous() {
		t.Errorf("kind: %+v", p)
	}
	// A system user is never an administrator and has no account.
	if p.AccountID() != 0 || p.IsAdmin() || p.ID() != "sysuser-abc" || p.Type() != "system_user" {
		t.Errorf("got %d %v %q %q", p.AccountID(), p.IsAdmin(), p.ID(), p.Type())
	}
	if got, want := p.Audit(), (audit.Actor{Type: audit.SystemUser, ID: "sysuser-abc"}); got != want {
		t.Errorf("Audit() = %+v, want %+v", got, want)
	}
	if _, err := principal.SystemUser(""); err == nil {
		t.Error("SystemUser(\"\") succeeded")
	}
}

func TestAnonymous(t *testing.T) {
	for name, p := range map[string]principal.Principal{"Anonymous": principal.Anonymous, "zero value": {}} {
		if !p.IsAnonymous() || p.IsUser() || p.IsAdmin() || p.AccountID() != 0 || p.ID() != "" || p.Type() != "anonymous" {
			t.Errorf("%s: %+v", name, p)
		}
		if p.Audit() != audit.AnonymousActor {
			t.Errorf("%s: Audit() = %+v", name, p.Audit())
		}
	}
}
