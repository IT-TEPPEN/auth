package claims

import (
	"errors"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func systemSubject(t *testing.T) value.SystemSubject {
	t.Helper()
	id, err := value.NewSystemUserID("sysuser-abcd1234")
	if err != nil {
		t.Fatal(err)
	}
	return value.SystemSubject{ID: id, Name: "batch", OwnerID: 7, Active: true, ApplicationURLs: []string{"https://a", "https://b"}}
}

func TestSystemAccessClaims(t *testing.T) {
	c, err := SystemAccessClaims(systemSubject(t))
	if err != nil {
		t.Fatal(err)
	}
	if c["sub"] != "sysuser-abcd1234" || c["user_type"] != "system_user" || c["name"] != "batch" || c["owner_id"] != int64(7) ||
		!slices.Equal(c["aud"].([]string), []string{"https://a", "https://b"}) {
		t.Errorf("claims = %v", c)
	}
}

func TestSystemTokensNeedAnUsableSystemUserWithApplications(t *testing.T) {
	inactive := systemSubject(t)
	inactive.Active = false
	deleted := systemSubject(t)
	deleted.Deleted = true
	noApp := systemSubject(t)
	noApp.ApplicationURLs = nil

	for name, c := range map[string]struct {
		s    value.SystemSubject
		want error
	}{
		"inactive": {inactive, ErrSystemUserUnavailable},
		"deleted":  {deleted, ErrSystemUserUnavailable},
		"no app":   {noApp, ErrNoApplication},
	} {
		if _, err := SystemAccessClaims(c.s); !errors.Is(err, c.want) {
			t.Errorf("%s access: %v", name, err)
		}
		if _, err := SystemRefreshClaims(c.s); !errors.Is(err, c.want) {
			t.Errorf("%s refresh: %v", name, err)
		}
	}
}

// A temporary token needs no application, only a system user that is not stopped or deleted.
func TestSystemUserAvailable(t *testing.T) {
	noApp := systemSubject(t)
	noApp.ApplicationURLs = nil
	if err := SystemUserAvailable(noApp); err != nil {
		t.Errorf("no app: %v", err)
	}
	inactive := systemSubject(t)
	inactive.Active = false
	deleted := systemSubject(t)
	deleted.Deleted = true
	for name, s := range map[string]value.SystemSubject{"inactive": inactive, "deleted": deleted} {
		if err := SystemUserAvailable(s); !errors.Is(err, ErrSystemUserUnavailable) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestParseSystemRefreshClaims(t *testing.T) {
	c, _ := SystemRefreshClaims(systemSubject(t))
	if id, ok := ParseSystemRefreshClaims(c); !ok || id.String() != "sysuser-abcd1234" {
		t.Errorf("got %v %v", id, ok)
	}
	// A user's refresh token has id and key, not sub and user_type.
	if _, ok := ParseSystemRefreshClaims(map[string]any{"id": 7.0, "key": "k"}); ok {
		t.Error("a user's refresh token must be rejected")
	}
}
