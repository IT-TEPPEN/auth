package model

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

var t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func newUser(t *testing.T, urls ...string) *SystemUser {
	t.Helper()
	id, _ := value.NewID("sysuser-abcd1234")
	name, _ := value.NewName("batch")
	owner, _ := value.NewAccountID(7)
	us, err := value.NewApplicationURLs(urls)
	if err != nil {
		t.Fatal(err)
	}
	u, err := NewSystemUser(id, name, owner, us, t0)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func secret(t *testing.T, c string) value.AccessKeySecret {
	t.Helper()
	s, err := value.NewAccessKeySecret(strings.Repeat(c, value.AccessKeySecretRandomLength))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func keyID(t *testing.T, n int) value.AccessKeyID {
	t.Helper()
	id, err := value.NewAccessKeyID("00000000-0000-4000-8000-00000000000" + string(rune('0'+n)))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func issue(t *testing.T, u *SystemUser, n int, lifetime value.KeyLifetime) (*AccessKey, value.AccessKeySecret) {
	t.Helper()
	name := "key"
	kn, _ := value.NewAccessKeyName(&name)
	s := secret(t, string(rune('a'+n)))
	k, err := u.IssueAccessKey(keyID(t, n), kn, value.NewDescription(nil), s, u.Owner(), lifetime, t0)
	if err != nil {
		t.Fatal(err)
	}
	return k, s
}

func lifetime(t *testing.T, amount int64, unit string) value.KeyLifetime {
	t.Helper()
	l, err := value.NewKeyLifetime(&amount, &unit)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestNewSystemUser(t *testing.T) {
	u := newUser(t, "https://a")
	if !u.IsActive() || u.IsDeleted() || len(u.ApplicationURLs()) != 1 || !u.CreatedAt().Equal(t0) || !u.UpdatedAt().Equal(t0) {
		t.Errorf("unexpected new system user: %+v", u)
	}
	name, _ := value.NewName("x")
	owner, _ := value.NewAccountID(1)
	if _, err := NewSystemUser(value.ID{}, name, owner, nil, t0); !errors.Is(err, value.ErrInvalidID) {
		t.Errorf("zero ID: %v", err)
	}
}

func TestApplicationURLs(t *testing.T) {
	u := newUser(t, "https://a", "https://b")
	later := t0.Add(time.Hour)

	same, _ := value.NewApplicationURLs([]string{"https://a"})
	_ = u.AddApplicationURLs(same, later)
	if !u.UpdatedAt().Equal(t0) {
		t.Error("adding a URL it already has must not change the update time")
	}
	added, _ := value.NewApplicationURLs([]string{"https://c"})
	_ = u.AddApplicationURLs(added, later)
	if got := u.ApplicationURLs(); len(got) != 3 || got[2].String() != "https://c" || !u.UpdatedAt().Equal(later) {
		t.Errorf("after add: %v %v", got, u.UpdatedAt())
	}

	unknown, _ := value.NewApplicationURLs([]string{"https://x"})
	_ = u.RemoveApplicationURLs(unknown, later.Add(time.Hour))
	if !u.UpdatedAt().Equal(later) {
		t.Error("removing a URL it does not have must not change the update time")
	}
	removed, _ := value.NewApplicationURLs([]string{"https://a"})
	_ = u.RemoveApplicationURLs(removed, later)
	if got := u.ApplicationURLs(); len(got) != 2 || got[0].String() != "https://b" {
		t.Errorf("after remove: %v", got)
	}
}

func TestDeletedSystemUserCannotChange(t *testing.T) {
	u := newUser(t)
	if err := u.Delete(t0); err != nil {
		t.Fatal(err)
	}
	if u.IsActive() || !u.IsDeleted() {
		t.Error("a deleted system user must be inactive")
	}
	name, _ := value.NewName("new")
	if err := u.Rename(name, t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("Rename: %v", err)
	}
	if err := u.AddApplicationURLs(nil, t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("AddApplicationURLs: %v", err)
	}
	if err := u.RemoveApplicationURLs(nil, t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("RemoveApplicationURLs: %v", err)
	}
	kn, _ := value.NewAccessKeyName(new(string))
	if _, err := u.IssueAccessKey(keyID(t, 1), kn, value.NewDescription(nil), secret(t, "a"), u.Owner(), value.KeyLifetime{}, t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("IssueAccessKey: %v", err)
	}
	if err := u.Delete(t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("Delete twice: %v", err)
	}
}

func TestDeleteWithAccessKeys(t *testing.T) {
	u := newUser(t)
	issue(t, u, 1, lifetime(t, 1, "hour"))
	if err := u.Delete(t0); !errors.Is(err, ErrHasAccessKeys) {
		t.Errorf("with a key: %v", err)
	}
	// Expired keys do not count.
	if err := u.Delete(t0.Add(time.Hour)); err != nil {
		t.Errorf("with an expired key only: %v", err)
	}
}

func TestExpiredAccessKeysAreGone(t *testing.T) {
	u := newUser(t)
	k1, _ := issue(t, u, 1, value.KeyLifetime{})
	k2, _ := issue(t, u, 2, lifetime(t, 1, "second"))
	later := t0.Add(time.Second)

	if got := u.AccessKeys(t0); len(got) != 2 {
		t.Errorf("before expiry: %d keys", len(got))
	}
	if got := u.AccessKeys(later); len(got) != 1 || got[0] != k1 {
		t.Errorf("after expiry: %v", got)
	}
	if _, err := u.AccessKey(k2.ID(), later); !errors.Is(err, ErrAccessKeyNotFound) {
		t.Errorf("AccessKey: %v", err)
	}
	if _, err := u.SetAccessKeyActive(k2.ID(), false, later); !errors.Is(err, ErrAccessKeyNotFound) {
		t.Errorf("SetAccessKeyActive: %v", err)
	}
	if err := u.RemoveAccessKey(k2.ID(), later); !errors.Is(err, ErrAccessKeyNotFound) {
		t.Errorf("RemoveAccessKey: %v", err)
	}
	if len(u.AllAccessKeys()) != 2 {
		t.Error("expired keys stay in the aggregate until they are saved")
	}
}

func TestAccessKeysAreOrderedByID(t *testing.T) {
	u := newUser(t)
	issue(t, u, 2, value.KeyLifetime{})
	issue(t, u, 1, value.KeyLifetime{})
	if got := u.AccessKeys(t0); got[0].ID() != keyID(t, 1) {
		t.Errorf("first key = %s", got[0].ID().String())
	}
}

func TestAuthenticate(t *testing.T) {
	u := newUser(t)
	k1, s1 := issue(t, u, 1, value.KeyLifetime{})
	k2, s2 := issue(t, u, 2, lifetime(t, 1, "second"))

	if got, err := u.Authenticate(s1.Hash(), t0); err != nil || got != k1 {
		t.Errorf("active key: %v %v", got, err)
	}
	if got, err := u.Authenticate(s2.Hash(), t0); err != nil || got != k2 {
		t.Errorf("key before expiry: %v %v", got, err)
	}
	if _, err := u.Authenticate(s2.Hash(), t0.Add(time.Second)); !errors.Is(err, ErrInvalidAccessKey) {
		t.Errorf("expired key: %v", err)
	}
	if _, err := u.SetAccessKeyActive(k1.ID(), false, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Authenticate(s1.Hash(), t0); !errors.Is(err, ErrInvalidAccessKey) {
		t.Errorf("inactive key: %v", err)
	}
	if _, err := u.Authenticate(value.HashAccessKey("unknown"), t0); !errors.Is(err, ErrInvalidAccessKey) {
		t.Errorf("unknown key: %v", err)
	}
}

func TestRemoveAccessKey(t *testing.T) {
	u := newUser(t)
	k1, _ := issue(t, u, 1, value.KeyLifetime{})
	issue(t, u, 2, value.KeyLifetime{})
	if err := u.RemoveAccessKey(k1.ID(), t0); err != nil {
		t.Fatal(err)
	}
	if got := u.AccessKeys(t0); len(got) != 1 || got[0].ID() != keyID(t, 2) {
		t.Errorf("after remove: %v", got)
	}
}

func account(t *testing.T, id int64) value.AccountID {
	t.Helper()
	a, err := value.NewAccountID(id)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestOwnerIsTheFirstManager(t *testing.T) {
	u := newUser(t)
	if !u.IsManagedBy(u.Owner()) || len(u.Managers()) != 1 {
		t.Errorf("managers of a new system user: %v", u.Managers())
	}
}

func TestManagers(t *testing.T) {
	u := newUser(t)
	t1 := t0.Add(time.Hour)

	if added, err := u.AddManager(account(t, 3), t1); !added || err != nil {
		t.Fatalf("AddManager: %v %v", added, err)
	}
	if added, err := u.AddManager(account(t, 3), t1.Add(time.Hour)); added || err != nil {
		t.Errorf("adding twice: %v %v", added, err)
	}
	if !u.UpdatedAt().Equal(t1) {
		t.Errorf("adding twice changed the update time: %v", u.UpdatedAt())
	}
	if got := u.Managers(); len(got) != 2 || got[0].Int64() != 3 || got[1].Int64() != 7 {
		t.Errorf("Managers are ordered by account ID: %v", got)
	}

	// The owner stays the owner after being removed as a manager.
	if err := u.RemoveManager(u.Owner(), t1); err != nil {
		t.Fatal(err)
	}
	if u.IsManagedBy(u.Owner()) || u.Owner().Int64() != 7 {
		t.Errorf("after removing the owner: managers %v, owner %v", u.Managers(), u.Owner())
	}
	if err := u.RemoveManager(account(t, 7), t1); !errors.Is(err, ErrNotManager) {
		t.Errorf("removing a non-manager: %v", err)
	}
	if err := u.RemoveManager(account(t, 3), t1); !errors.Is(err, ErrLastManager) {
		t.Errorf("removing the last manager: %v", err)
	}
	if _, err := u.AddManager(value.AccountID{}, t1); !errors.Is(err, value.ErrInvalidAccountID) {
		t.Errorf("zero account: %v", err)
	}
}

func TestDeletedSystemUserKeepsItsManagers(t *testing.T) {
	u := newUser(t)
	if err := u.Delete(t0); err != nil {
		t.Fatal(err)
	}
	if _, err := u.AddManager(account(t, 3), t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("AddManager: %v", err)
	}
	if err := u.RemoveManager(u.Owner(), t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("RemoveManager: %v", err)
	}
}

func TestSetActive(t *testing.T) {
	u := newUser(t)
	t1 := t0.Add(time.Hour)
	if changed, err := u.SetActive(true, t1); changed || err != nil || !u.UpdatedAt().Equal(t0) {
		t.Errorf("already active: %v %v", changed, err)
	}
	if changed, err := u.SetActive(false, t1); !changed || err != nil || u.IsActive() || !u.UpdatedAt().Equal(t1) {
		t.Errorf("deactivate: %v %v", changed, err)
	}
	if changed, err := u.SetActive(true, t1); !changed || err != nil || !u.IsActive() {
		t.Errorf("reactivate: %v %v", changed, err)
	}
	if err := u.Delete(t1); err != nil {
		t.Fatal(err)
	}
	if _, err := u.SetActive(true, t1); !errors.Is(err, ErrDeleted) {
		t.Errorf("deleted: %v", err)
	}
}

func TestDeleteRemovingAccessKeys(t *testing.T) {
	u := newUser(t)
	issue(t, u, 1, value.KeyLifetime{})
	issue(t, u, 2, lifetime(t, 1, "second"))
	later := t0.Add(time.Second)
	if removed, err := u.DeleteWithAccessKeys(later); removed != 1 || err != nil {
		t.Fatalf("removed %d keys: %v", removed, err)
	}
	if !u.IsDeleted() || len(u.AllAccessKeys()) != 0 {
		t.Errorf("deleted %v, keys %v", u.IsDeleted(), u.AllAccessKeys())
	}
	if _, err := u.DeleteWithAccessKeys(later); !errors.Is(err, ErrDeleted) {
		t.Errorf("twice: %v", err)
	}
}
