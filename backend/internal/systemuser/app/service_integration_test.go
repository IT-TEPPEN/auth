//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/audit/audittest"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
	"github.com/IT-TEPPEN/auth/internal/systemuser/infra"
)

var pg *pgtest.Server

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	if pg, err = pgtest.Start(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	pg.Stop(ctx)
	os.Exit(code)
}

var (
	owner = principaltest.User(7, false)
	other = principaltest.User(8, false)
	admin = principaltest.User(9, true)
)

// clock lets a test move time forward.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newService(t *testing.T) (*app.Service, *clock) {
	t.Helper()
	service, c, _ := newServiceAndLog(t)
	return service, c
}

func newServiceAndLog(t *testing.T) (*app.Service, *clock, *audittest.Log) {
	t.Helper()
	service, c, log, _ := newServiceWithAccounts(t)
	return service, c, log
}

func newServiceWithAccounts(t *testing.T) (*app.Service, *clock, *audittest.Log, *fakeAccountStatus) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	ctx := context.Background()
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// system users reference users (owner, managers and key creator). 10 is deactivated (see fakeAccountStatus).
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES
		(7, 'a@example.com', 'x'), (8, 'b@example.com', 'x'), (9, 'admin@example.com', 'x'), (10, 'gone@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	c := &clock{now: time.Now().Truncate(time.Microsecond)}
	db := database.NewDB(pool)
	log := &audittest.Log{}
	accountStatus := &fakeAccountStatus{deactivated: map[int64]bool{10: true}}
	service := app.NewService(app.Deps{
		TransactorPort: db, AuditLogPort: log, SystemUserRepository: infra.NewPostgresSystemUserRepository(db),
		AccountStatusPort: accountStatus, Now: c.Now,
	})
	return service, c, log, accountStatus
}

// fakeAccountStatus stands in for the account context: 7 to 10 exist; a test may deactivate them.
type fakeAccountStatus struct {
	mu          sync.Mutex
	deactivated map[int64]bool
}

func (a *fakeAccountStatus) IsActive(_ context.Context, id int64) (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return id >= 7 && id <= 10 && !a.deactivated[id], nil
}

func (a *fakeAccountStatus) deactivate(id int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.deactivated[id] = true
}

func ptr[T any](v T) *T { return &v }

func create(t *testing.T, service *app.Service, name string, urls ...string) *domain.SystemUser {
	t.Helper()
	d, err := service.Create(context.Background(), owner, name, urls)
	if err != nil {
		t.Fatal(err)
	}
	return d.SystemUser
}

func issue(t *testing.T, service *app.Service, id string, in app.AccessKeyInput) *app.IssuedAccessKey {
	t.Helper()
	if in.Name == nil {
		in.Name = ptr("key")
	}
	k, err := service.IssueAccessKey(context.Background(), owner, id, in)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestCreateAndReadBack(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	u := create(t, service, "batch", "https://a", "https://b", "https://a")

	got, err := service.Get(ctx, u.ID().String())
	if err != nil {
		t.Fatal(err)
	}
	g := got.SystemUser
	if g.Name().String() != "batch" || g.Owner().Int64() != 7 || !g.IsActive() || g.IsDeleted() ||
		len(g.ApplicationURLs()) != 2 || !g.CreatedAt().Equal(u.CreatedAt()) {
		t.Errorf("read back %+v", g)
	}
}

func TestNamesAreUnique(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	a := create(t, service, "a")
	create(t, service, "b")

	if _, err := service.Create(ctx, owner, "a", nil); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Create with a taken name: %v", err)
	}
	if _, err := service.Rename(ctx, owner, a.ID().String(), "b"); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Rename to a taken name: %v", err)
	}
	if _, err := service.Rename(ctx, owner, a.ID().String(), "a"); err != nil {
		t.Errorf("Rename to its own name: %v", err)
	}
	// A deleted system user keeps its name (as in the Python version).
	if err := service.Delete(ctx, owner, a.ID().String()); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(ctx, owner, "a", nil); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Create with a deleted system user's name: %v", err)
	}
}

func TestOnlyAdminOrOwnerMayChange(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	u := create(t, service, "batch")
	id := u.ID().String()

	if _, err := service.Rename(ctx, other, id, "x"); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("Rename: %v", err)
	}
	if _, err := service.AddApplicationURLs(ctx, other, id, []string{"https://x"}); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("AddApplicationURLs: %v", err)
	}
	if _, err := service.IssueAccessKey(ctx, other, id, app.AccessKeyInput{Name: ptr("k")}); !errors.Is(err, app.ErrNotAllowedIssueKey) {
		t.Errorf("IssueAccessKey: %v", err)
	}
	if err := service.Delete(ctx, other, id); !errors.Is(err, app.ErrNotAllowedDelete) {
		t.Errorf("Delete: %v", err)
	}
	if _, err := service.Rename(ctx, admin, id, "renamed"); err != nil {
		t.Errorf("admin Rename: %v", err)
	}
}

func TestAccessKeys(t *testing.T) {
	ctx := context.Background()
	service, c := newService(t)
	u := create(t, service, "batch", "https://a")
	id := u.ID().String()

	forever := issue(t, service, id, app.AccessKeyInput{Description: ptr("d")})
	short := issue(t, service, id, app.AccessKeyInput{ExpiresIn: ptr(int64(1)), ExpiresInUnit: ptr("minute")})

	keys, err := service.AccessKeys(ctx, id)
	if err != nil || len(keys) != 2 {
		t.Fatalf("AccessKeys = %v, %v", keys, err)
	}
	k, err := service.AccessKey(ctx, id, forever.Key.ID().String())
	if err != nil || *k.Description().Ptr() != "d" || k.CreatedBy().Int64() != 7 || k.ExpiresAt() != nil {
		t.Errorf("AccessKey = %+v, %v", k, err)
	}

	// The key's value signs in; only its hash is stored.
	if got, err := service.Authenticate(ctx, forever.Secret.Reveal()); err != nil || got.ID() != u.ID() {
		t.Errorf("Authenticate = %v, %v", got, err)
	}
	if _, err := service.Authenticate(ctx, "SYSUSER-ACCESS-KEY-unknown"); !errors.Is(err, domain.ErrInvalidAccessKey) {
		t.Errorf("unknown key: %v", err)
	}

	// Turned off, it no longer signs in.
	if _, err := service.SetAccessKeyActive(ctx, owner, id, forever.Key.ID().String(), ptr(false)); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Authenticate(ctx, forever.Secret.Reveal()); !errors.Is(err, domain.ErrInvalidAccessKey) {
		t.Errorf("inactive key: %v", err)
	}

	// After it expires, a key is gone.
	c.Add(time.Minute)
	if keys, _ := service.AccessKeys(ctx, id); len(keys) != 1 {
		t.Errorf("after expiry: %d keys", len(keys))
	}
	if _, err := service.Authenticate(ctx, short.Secret.Reveal()); !errors.Is(err, domain.ErrInvalidAccessKey) {
		t.Errorf("expired key: %v", err)
	}
	if err := service.RemoveAccessKey(ctx, owner, id, short.Key.ID().String()); !errors.Is(err, domain.ErrAccessKeyNotFound) {
		t.Errorf("remove an expired key: %v", err)
	}

	// A system user with keys cannot be deleted; without them it can.
	if err := service.Delete(ctx, owner, id); !errors.Is(err, domain.ErrHasAccessKeys) {
		t.Errorf("Delete with a key: %v", err)
	}
	if err := service.RemoveAccessKey(ctx, owner, id, forever.Key.ID().String()); err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(ctx, owner, id); err != nil {
		t.Errorf("Delete with only an expired key: %v", err)
	}
}

func TestDeletedSystemUser(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	u := create(t, service, "batch")
	id := u.ID().String()
	if err := service.Delete(ctx, owner, id); err != nil {
		t.Fatal(err)
	}

	d, err := service.Get(ctx, id)
	if err != nil || !d.SystemUser.IsDeleted() || d.SystemUser.IsActive() {
		t.Errorf("Get = %+v, %v", d, err)
	}
	if _, err := service.Rename(ctx, owner, id, "x"); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Rename: %v", err)
	}
	if _, err := service.IssueAccessKey(ctx, owner, id, app.AccessKeyInput{Name: ptr("k")}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("IssueAccessKey: %v", err)
	}
	if err := service.Delete(ctx, owner, id); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Delete twice: %v", err)
	}
}

func TestList(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	a := create(t, service, "a")
	b := create(t, service, "b")
	if _, err := service.Create(ctx, other, "c", nil); err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(ctx, owner, b.ID().String()); err != nil {
		t.Fatal(err)
	}

	ids := func(q app.ListQuery) []string {
		t.Helper()
		users, err := service.List(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, u := range users {
			out = append(out, u.ID().String())
		}
		return out
	}
	if got := ids(app.ListQuery{Owner: ptr(int64(7)), Active: domain.Yes, Deleted: domain.No}); len(got) != 1 || got[0] != a.ID().String() {
		t.Errorf("owner 7, active, not deleted: %v", got)
	}
	if got := ids(app.ListQuery{Owner: ptr(int64(7)), Active: domain.Both, Deleted: domain.Yes}); len(got) != 1 || got[0] != b.ID().String() {
		t.Errorf("owner 7, deleted: %v", got)
	}
	if got := ids(app.ListQuery{Active: domain.Both, Deleted: domain.Both}); len(got) != 3 {
		t.Errorf("all: %v", got)
	}
	if got := ids(app.ListQuery{Owner: ptr(int64(0)), Active: domain.Both, Deleted: domain.Both}); len(got) != 0 {
		t.Errorf("owner 0: %v", got)
	}
}

// Changes to one system user run one after another (the row is locked), so none is lost.
func TestConcurrentChangesAreNotLost(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	u := create(t, service, "batch")
	id := u.ID().String()

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := service.AddApplicationURLs(ctx, owner, id, []string{fmt.Sprintf("https://%d", i)}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	d, err := service.Get(ctx, id)
	if err != nil || len(d.SystemUser.ApplicationURLs()) != 10 {
		t.Errorf("URLs = %v, %v", d.SystemUser.ApplicationURLs(), err)
	}
}

func TestChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	service, c, log := newServiceAndLog(t)
	u := create(t, service, "batch", "https://a")
	id := u.ID().String()
	must := func(_ any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(service.Rename(ctx, owner, id, "renamed"))
	must(service.Rename(ctx, owner, id, "renamed")) // unchanged: not recorded
	must(service.AddApplicationURLs(ctx, admin, id, []string{"https://b"}))
	must(service.AddApplicationURLs(ctx, admin, id, []string{"https://b"})) // unchanged
	must(service.RemoveApplicationURLs(ctx, owner, id, []string{"https://a"}))
	key := issue(t, service, id, app.AccessKeyInput{ExpiresIn: ptr(int64(1)), ExpiresInUnit: ptr("day")})
	kid := key.Key.ID().String()
	must(service.SetAccessKeyActive(ctx, owner, id, kid, ptr(false)))
	must(service.SetAccessKeyActive(ctx, owner, id, kid, ptr(false))) // unchanged
	must(service.SetAccessKeyActive(ctx, owner, id, kid, nil))        // only reads

	// Refusals are recorded by the HTTP layer from the audit.Denial; here they record nothing.
	refusals := []struct {
		err    error
		action string
		target string
	}{
		{func() error { _, err := service.Rename(ctx, other, id, "x"); return err }(), "system_users:update", "system_users/" + id},
		{service.Delete(ctx, other, id), "system_users:delete", "system_users/" + id},
		{func() error {
			_, err := service.IssueAccessKey(ctx, other, id, app.AccessKeyInput{Name: ptr("k")})
			return err
		}(), "access_keys:create", "-"},
		{service.RemoveAccessKey(ctx, other, id, kid), "access_keys:delete", "access_keys/" + kid},
	}
	for _, r := range refusals {
		d := new(audit.Denial)
		if !errors.As(r.err, &d) {
			t.Errorf("%s: err = %v", r.action, r.err)
			continue
		}
		target := "-"
		if d.Target != nil {
			target = d.Target.Type + "/" + d.Target.ID
		}
		if d.Action != r.action || target != r.target || d.Event(audit.UserActor(8)).Validate() != nil {
			t.Errorf("denial = %+v, want %s %s", d, r.action, r.target)
		}
	}

	if err := service.RemoveAccessKey(ctx, owner, id, kid); err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(ctx, owner, id); err != nil {
		t.Fatal(err)
	}

	want := fmt.Sprintf(`user/7 system_users:create system_users/%[1]s success
user/7 system_users:update system_users/%[1]s success
user/9 system_users:update system_users/%[1]s success
user/7 system_users:update system_users/%[1]s success
user/7 access_keys:create access_keys/%[2]s success
user/7 access_keys:update access_keys/%[2]s success
user/7 access_keys:delete access_keys/%[2]s success
user/7 system_users:delete system_users/%[1]s success`, id, kid)
	if got := log.Summary(); got != want {
		t.Errorf("audit log:\n%s\nwant:\n%s", got, want)
	}
	expires := c.Now().AddDate(0, 0, 1)
	wantDetails := fmt.Sprintf(`map[application_urls:[https://a] name:batch]
map[after:map[name:renamed] before:map[name:batch]]
map[after:map[application_urls:[https://a https://b]] before:map[application_urls:[https://a]]]
map[after:map[application_urls:[https://b]] before:map[application_urls:[https://a https://b]]]
map[expires_at:%[2]v name:key system_user_id:%[1]s]
map[after:map[is_active:false] before:map[is_active:true] system_user_id:%[1]s]
map[name:key system_user_id:%[1]s]
map[name:renamed]`, id, expires)
	if got := log.Details(); got != wantDetails {
		t.Errorf("details:\n%s\nwant:\n%s", got, wantDetails)
	}
	// The key's value is never recorded.
	if strings.Contains(fmt.Sprint(log.Events()), key.Secret.Reveal()) {
		t.Error("アクセスキーの値が監査ログにあります")
	}
}
