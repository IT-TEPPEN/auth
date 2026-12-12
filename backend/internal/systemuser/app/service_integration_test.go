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

func newUsecases(t *testing.T) (*systemUserUsecases, *clock) {
	t.Helper()
	usecases, c, _ := newUsecasesAndLog(t)
	return usecases, c
}

func newUsecasesAndLog(t *testing.T) (*systemUserUsecases, *clock, *audittest.Log) {
	t.Helper()
	usecases, c, log, _ := newUsecasesWithAccounts(t)
	return usecases, c, log
}

func newUsecasesWithAccounts(t *testing.T) (*systemUserUsecases, *clock, *audittest.Log, *fakeAccountStatus) {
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
	repository := infra.NewPostgresSystemUserRepository(db)
	usecases := &systemUserUsecases{
		ListSystemUsersUsecase: app.NewListSystemUsersUsecase(app.ListSystemUsersDeps{SystemUserRepository: repository}),
		GetSystemUserUsecase:   app.NewGetSystemUserUsecase(app.GetSystemUserDeps{SystemUserRepository: repository, Now: c.Now}),
		CreateSystemUserUsecase: app.NewCreateSystemUserUsecase(app.CreateSystemUserDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		RenameSystemUserUsecase: app.NewRenameSystemUserUsecase(app.RenameSystemUserDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		AddApplicationURLsUsecase: app.NewAddApplicationURLsUsecase(app.AddApplicationURLsDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		RemoveApplicationURLsUsecase: app.NewRemoveApplicationURLsUsecase(app.RemoveApplicationURLsDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		DeleteSystemUserUsecase: app.NewDeleteSystemUserUsecase(app.DeleteSystemUserDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		SetSystemUserActiveUsecase: app.NewSetSystemUserActiveUsecase(app.SetSystemUserActiveDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		AddManagerUsecase: app.NewAddManagerUsecase(app.AddManagerDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, AccountStatusPort: accountStatus, Now: c.Now,
		}),
		RemoveManagerUsecase: app.NewRemoveManagerUsecase(app.RemoveManagerDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, AccountStatusPort: accountStatus, Now: c.Now,
		}),
		ListAccessKeysUsecase: app.NewListAccessKeysUsecase(app.ListAccessKeysDeps{SystemUserRepository: repository, Now: c.Now}),
		GetAccessKeyUsecase:   app.NewGetAccessKeyUsecase(app.GetAccessKeyDeps{SystemUserRepository: repository, Now: c.Now}),
		IssueAccessKeyUsecase: app.NewIssueAccessKeyUsecase(app.IssueAccessKeyDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		SetAccessKeyActiveUsecase: app.NewSetAccessKeyActiveUsecase(app.SetAccessKeyActiveDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		RemoveAccessKeyUsecase: app.NewRemoveAccessKeyUsecase(app.RemoveAccessKeyDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		ListSolelyManagedSystemUsersUsecase: app.NewListSolelyManagedSystemUsersUsecase(app.ListSolelyManagedSystemUsersDeps{
			SystemUserRepository: repository, AccountStatusPort: accountStatus,
		}),
		DeleteSystemUserWithAccessKeysUsecase: app.NewDeleteSystemUserWithAccessKeysUsecase(app.DeleteSystemUserWithAccessKeysDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		RemoveManagerFromAllSystemUsersUsecase: app.NewRemoveManagerFromAllSystemUsersUsecase(app.RemoveManagerFromAllSystemUsersDeps{
			TransactorPort: db, AuditLogPort: log, SystemUserRepository: repository, Now: c.Now,
		}),
		AuthenticateAccessKeyUsecase: app.NewAuthenticateAccessKeyUsecase(app.AuthenticateAccessKeyDeps{
			SystemUserRepository: repository, Now: c.Now,
		}),
	}
	return usecases, c, log, accountStatus
}

// systemUserUsecases are the use cases under test, sharing one repository and clock as in cmd/server.
type systemUserUsecases struct {
	ListSystemUsersUsecase       *app.ListSystemUsersUsecase
	GetSystemUserUsecase         *app.GetSystemUserUsecase
	CreateSystemUserUsecase      *app.CreateSystemUserUsecase
	RenameSystemUserUsecase      *app.RenameSystemUserUsecase
	AddApplicationURLsUsecase    *app.AddApplicationURLsUsecase
	RemoveApplicationURLsUsecase *app.RemoveApplicationURLsUsecase
	DeleteSystemUserUsecase      *app.DeleteSystemUserUsecase
	SetSystemUserActiveUsecase   *app.SetSystemUserActiveUsecase
	AddManagerUsecase            *app.AddManagerUsecase
	RemoveManagerUsecase         *app.RemoveManagerUsecase
	ListAccessKeysUsecase        *app.ListAccessKeysUsecase
	GetAccessKeyUsecase          *app.GetAccessKeyUsecase
	IssueAccessKeyUsecase        *app.IssueAccessKeyUsecase
	SetAccessKeyActiveUsecase    *app.SetAccessKeyActiveUsecase
	RemoveAccessKeyUsecase       *app.RemoveAccessKeyUsecase
	// Called by other contexts, not by the HTTP API.
	ListSolelyManagedSystemUsersUsecase    *app.ListSolelyManagedSystemUsersUsecase
	DeleteSystemUserWithAccessKeysUsecase  *app.DeleteSystemUserWithAccessKeysUsecase
	RemoveManagerFromAllSystemUsersUsecase *app.RemoveManagerFromAllSystemUsersUsecase
	AuthenticateAccessKeyUsecase           *app.AuthenticateAccessKeyUsecase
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

func create(t *testing.T, usecases *systemUserUsecases, name string, urls ...string) *domain.SystemUser {
	t.Helper()
	d, err := usecases.CreateSystemUserUsecase.Run(context.Background(), app.CreateSystemUserInput{Actor: owner, Name: name, ApplicationURLs: urls})
	if err != nil {
		t.Fatal(err)
	}
	return d.SystemUser
}

// issue issues a key as the owner; input needs neither Actor nor SystemUserID.
func issue(t *testing.T, usecases *systemUserUsecases, id string, input app.IssueAccessKeyInput) app.IssueAccessKeyOutput {
	t.Helper()
	input.Actor, input.SystemUserID = owner, id
	if input.Name == nil {
		input.Name = ptr("key")
	}
	issued, err := usecases.IssueAccessKeyUsecase.Run(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	return issued
}

func TestCreateAndReadBack(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	u := create(t, usecases, "batch", "https://a", "https://b", "https://a")

	got, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{SystemUserID: u.ID().String()})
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
	usecases, _ := newUsecases(t)
	a := create(t, usecases, "a")
	create(t, usecases, "b")

	if _, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, Name: "a", ApplicationURLs: nil}); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Create with a taken name: %v", err)
	}
	if _, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: owner, SystemUserID: a.ID().String(), Name: "b"}); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Rename to a taken name: %v", err)
	}
	if _, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: owner, SystemUserID: a.ID().String(), Name: "a"}); err != nil {
		t.Errorf("Rename to its own name: %v", err)
	}
	// A deleted system user keeps its name (as in the Python version).
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: a.ID().String()}); err != nil {
		t.Fatal(err)
	}
	if _, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, Name: "a", ApplicationURLs: nil}); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Create with a deleted system user's name: %v", err)
	}
}

func TestOnlyAdminOrOwnerMayChange(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	u := create(t, usecases, "batch")
	id := u.ID().String()

	if _, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: other, SystemUserID: id, Name: "x"}); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("Rename: %v", err)
	}
	if _, err := usecases.AddApplicationURLsUsecase.Run(ctx, app.AddApplicationURLsInput{Actor: other, SystemUserID: id, ApplicationURLs: []string{"https://x"}}); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("AddApplicationURLs: %v", err)
	}
	if _, err := usecases.RemoveApplicationURLsUsecase.Run(ctx, app.RemoveApplicationURLsInput{Actor: other, SystemUserID: id, ApplicationURLs: []string{"https://x"}}); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("RemoveApplicationURLs: %v", err)
	}
	if _, err := usecases.IssueAccessKeyUsecase.Run(ctx, app.IssueAccessKeyInput{Actor: other, SystemUserID: id, Name: ptr("k")}); !errors.Is(err, app.ErrNotAllowedIssueKey) {
		t.Errorf("IssueAccessKey: %v", err)
	}
	keyID := issue(t, usecases, id, app.IssueAccessKeyInput{}).AccessKey.ID().String()
	if _, err := usecases.SetAccessKeyActiveUsecase.Run(ctx, app.SetAccessKeyActiveInput{Actor: other, SystemUserID: id, AccessKeyID: keyID, Active: ptr(false)}); !errors.Is(err, app.ErrNotAllowedUpdateKey) {
		t.Errorf("SetAccessKeyActive: %v", err)
	}
	if err := usecases.RemoveAccessKeyUsecase.Run(ctx, app.RemoveAccessKeyInput{Actor: other, SystemUserID: id, AccessKeyID: keyID}); !errors.Is(err, app.ErrNotAllowedRemoveKey) {
		t.Errorf("RemoveAccessKey: %v", err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: other, SystemUserID: id}); !errors.Is(err, app.ErrNotAllowedDelete) {
		t.Errorf("Delete: %v", err)
	}
	if _, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: admin, SystemUserID: id, Name: "renamed"}); err != nil {
		t.Errorf("admin Rename: %v", err)
	}
}

func TestAccessKeys(t *testing.T) {
	ctx := context.Background()
	usecases, c := newUsecases(t)
	u := create(t, usecases, "batch", "https://a")
	id := u.ID().String()

	forever := issue(t, usecases, id, app.IssueAccessKeyInput{Description: ptr("d")})
	short := issue(t, usecases, id, app.IssueAccessKeyInput{ExpiresIn: ptr(int64(1)), ExpiresInUnit: ptr("minute")})

	listed, err := usecases.ListAccessKeysUsecase.Run(ctx, app.ListAccessKeysInput{SystemUserID: id})
	if err != nil || len(listed.AccessKeys) != 2 {
		t.Fatalf("AccessKeys = %v, %v", listed.AccessKeys, err)
	}
	got, err := usecases.GetAccessKeyUsecase.Run(ctx, app.GetAccessKeyInput{SystemUserID: id, AccessKeyID: forever.AccessKey.ID().String()})
	if key := got.AccessKey; err != nil || *key.Description().Ptr() != "d" || key.CreatedBy().Int64() != 7 || key.ExpiresAt() != nil {
		t.Errorf("AccessKey = %+v, %v", key, err)
	}

	// The key's value signs in; only its hash is stored.
	if authenticated, err := usecases.AuthenticateAccessKeyUsecase.Run(ctx, app.AuthenticateAccessKeyInput{AccessKey: forever.Secret.Reveal()}); err != nil || authenticated.SystemUser.ID() != u.ID() {
		t.Errorf("Authenticate = %v, %v", authenticated.SystemUser, err)
	}
	if _, err := usecases.AuthenticateAccessKeyUsecase.Run(ctx, app.AuthenticateAccessKeyInput{AccessKey: "SYSUSER-ACCESS-KEY-unknown"}); !errors.Is(err, domain.ErrInvalidAccessKey) {
		t.Errorf("unknown key: %v", err)
	}

	// Turned off, it no longer signs in.
	if _, err := usecases.SetAccessKeyActiveUsecase.Run(ctx, app.SetAccessKeyActiveInput{Actor: owner, SystemUserID: id, AccessKeyID: forever.AccessKey.ID().String(), Active: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := usecases.AuthenticateAccessKeyUsecase.Run(ctx, app.AuthenticateAccessKeyInput{AccessKey: forever.Secret.Reveal()}); !errors.Is(err, domain.ErrInvalidAccessKey) {
		t.Errorf("inactive key: %v", err)
	}

	// After it expires, a key is gone.
	c.Add(time.Minute)
	if listed, _ := usecases.ListAccessKeysUsecase.Run(ctx, app.ListAccessKeysInput{SystemUserID: id}); len(listed.AccessKeys) != 1 {
		t.Errorf("after expiry: %d keys", len(listed.AccessKeys))
	}
	if _, err := usecases.AuthenticateAccessKeyUsecase.Run(ctx, app.AuthenticateAccessKeyInput{AccessKey: short.Secret.Reveal()}); !errors.Is(err, domain.ErrInvalidAccessKey) {
		t.Errorf("expired key: %v", err)
	}
	if err := usecases.RemoveAccessKeyUsecase.Run(ctx, app.RemoveAccessKeyInput{Actor: owner, SystemUserID: id, AccessKeyID: short.AccessKey.ID().String()}); !errors.Is(err, domain.ErrAccessKeyNotFound) {
		t.Errorf("remove an expired key: %v", err)
	}

	// A system user with keys cannot be deleted; without them it can.
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: id}); !errors.Is(err, domain.ErrHasAccessKeys) {
		t.Errorf("Delete with a key: %v", err)
	}
	if err := usecases.RemoveAccessKeyUsecase.Run(ctx, app.RemoveAccessKeyInput{Actor: owner, SystemUserID: id, AccessKeyID: forever.AccessKey.ID().String()}); err != nil {
		t.Fatal(err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: id}); err != nil {
		t.Errorf("Delete with only an expired key: %v", err)
	}
}

func TestDeletedSystemUser(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	u := create(t, usecases, "batch")
	id := u.ID().String()
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: id}); err != nil {
		t.Fatal(err)
	}

	d, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{SystemUserID: id})
	if err != nil || !d.SystemUser.IsDeleted() || d.SystemUser.IsActive() {
		t.Errorf("Get = %+v, %v", d, err)
	}
	if _, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: owner, SystemUserID: id, Name: "x"}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Rename: %v", err)
	}
	if _, err := usecases.AddApplicationURLsUsecase.Run(ctx, app.AddApplicationURLsInput{Actor: owner, SystemUserID: id, ApplicationURLs: []string{"https://x"}}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("AddApplicationURLs: %v", err)
	}
	if _, err := usecases.RemoveApplicationURLsUsecase.Run(ctx, app.RemoveApplicationURLsInput{Actor: owner, SystemUserID: id, ApplicationURLs: []string{"https://x"}}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("RemoveApplicationURLs: %v", err)
	}
	if _, err := usecases.IssueAccessKeyUsecase.Run(ctx, app.IssueAccessKeyInput{Actor: owner, SystemUserID: id, Name: ptr("k")}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("IssueAccessKey: %v", err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: id}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Delete twice: %v", err)
	}

	// As in the Python version, the key operations do not look at whether the system user is deleted.
	// A deleted system user has no keys, so they answer that the key is not found.
	const keyID = "00000000-0000-0000-0000-000000000000"
	if listed, err := usecases.ListAccessKeysUsecase.Run(ctx, app.ListAccessKeysInput{SystemUserID: id}); err != nil || len(listed.AccessKeys) != 0 {
		t.Errorf("ListAccessKeys = %v, %v", listed.AccessKeys, err)
	}
	if _, err := usecases.GetAccessKeyUsecase.Run(ctx, app.GetAccessKeyInput{SystemUserID: id, AccessKeyID: keyID}); !errors.Is(err, domain.ErrAccessKeyNotFound) {
		t.Errorf("GetAccessKey: %v", err)
	}
	if _, err := usecases.SetAccessKeyActiveUsecase.Run(ctx, app.SetAccessKeyActiveInput{Actor: owner, SystemUserID: id, AccessKeyID: keyID, Active: ptr(false)}); !errors.Is(err, domain.ErrAccessKeyNotFound) {
		t.Errorf("SetAccessKeyActive: %v", err)
	}
	if err := usecases.RemoveAccessKeyUsecase.Run(ctx, app.RemoveAccessKeyInput{Actor: owner, SystemUserID: id, AccessKeyID: keyID}); !errors.Is(err, domain.ErrAccessKeyNotFound) {
		t.Errorf("RemoveAccessKey: %v", err)
	}
}

// As in the Python version, an unknown system user has no keys (not an error), but reading one of its
// keys is ErrNotFound.
func TestUnknownSystemUsersKeys(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	for _, id := range []string{"sysuser-99999999", "malformed"} {
		if listed, err := usecases.ListAccessKeysUsecase.Run(ctx, app.ListAccessKeysInput{SystemUserID: id}); err != nil || len(listed.AccessKeys) != 0 {
			t.Errorf("ListAccessKeys %s = %v, %v", id, listed.AccessKeys, err)
		}
		if _, err := usecases.GetAccessKeyUsecase.Run(ctx, app.GetAccessKeyInput{SystemUserID: id, AccessKeyID: "x"}); !errors.Is(err, app.ErrNotFound) {
			t.Errorf("GetAccessKey %s: %v", id, err)
		}
	}
}

func TestList(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	a := create(t, usecases, "a")
	b := create(t, usecases, "b")
	if _, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: other, Name: "c", ApplicationURLs: nil}); err != nil {
		t.Fatal(err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: b.ID().String()}); err != nil {
		t.Fatal(err)
	}

	ids := func(input app.ListSystemUsersInput) []string {
		t.Helper()
		output, err := usecases.ListSystemUsersUsecase.Run(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, systemUser := range output.SystemUsers {
			ids = append(ids, systemUser.ID().String())
		}
		return ids
	}
	if got := ids(app.ListSystemUsersInput{Owner: ptr(int64(7)), Active: domain.Yes, Deleted: domain.No}); len(got) != 1 || got[0] != a.ID().String() {
		t.Errorf("owner 7, active, not deleted: %v", got)
	}
	if got := ids(app.ListSystemUsersInput{Owner: ptr(int64(7)), Active: domain.Both, Deleted: domain.Yes}); len(got) != 1 || got[0] != b.ID().String() {
		t.Errorf("owner 7, deleted: %v", got)
	}
	if got := ids(app.ListSystemUsersInput{Active: domain.Both, Deleted: domain.Both}); len(got) != 3 {
		t.Errorf("all: %v", got)
	}
	if got := ids(app.ListSystemUsersInput{Owner: ptr(int64(0)), Active: domain.Both, Deleted: domain.Both}); len(got) != 0 {
		t.Errorf("owner 0: %v", got)
	}
}

// Changes to one system user run one after another (the row is locked), so none is lost.
func TestConcurrentChangesAreNotLost(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	u := create(t, usecases, "batch")
	id := u.ID().String()

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := usecases.AddApplicationURLsUsecase.Run(ctx, app.AddApplicationURLsInput{Actor: owner, SystemUserID: id, ApplicationURLs: []string{fmt.Sprintf("https://%d", i)}}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	d, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{SystemUserID: id})
	if err != nil || len(d.SystemUser.ApplicationURLs()) != 10 {
		t.Errorf("URLs = %v, %v", d.SystemUser.ApplicationURLs(), err)
	}
}

// The input is checked before the system user is read: a wrong input is reported even to someone
// who may not change the system user, or for a system user that does not exist.
func TestInputIsCheckedFirst(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	id := create(t, usecases, "batch").ID().String()
	tooLong := strings.Repeat("a", 65)
	_, want := domain.NewName(tooLong)
	if want == nil {
		t.Fatal("a 65-character name is accepted; pick another invalid name")
	}

	for _, systemUserID := range []string{id, "sysuser-99999999"} {
		_, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: other, SystemUserID: systemUserID, Name: tooLong})
		if err == nil || err.Error() != "systemuser.RenameSystemUserUsecase.Run: "+want.Error() {
			t.Errorf("Rename %s: %v, want %v", systemUserID, err, want)
		}
		_, err = usecases.AddApplicationURLsUsecase.Run(ctx, app.AddApplicationURLsInput{Actor: other, SystemUserID: systemUserID, ApplicationURLs: []string{""}})
		if err == nil || errors.Is(err, app.ErrNotAllowedUpdate) || errors.Is(err, app.ErrNotFound) {
			t.Errorf("AddApplicationURLs %s: %v, want the URL's error", systemUserID, err)
		}
		_, err = usecases.IssueAccessKeyUsecase.Run(ctx, app.IssueAccessKeyInput{Actor: other, SystemUserID: systemUserID})
		if err == nil || errors.Is(err, app.ErrNotAllowedIssueKey) || errors.Is(err, app.ErrNotFound) {
			t.Errorf("IssueAccessKey %s: %v, want the missing name's error", systemUserID, err)
		}
	}
}

// The database's unique constraint decides the name: of requests at the same time, one takes it and
// the others get ErrDuplicateName, and only the one that took it is recorded.
func TestConcurrentRequestsCannotTakeTheSameName(t *testing.T) {
	ctx := context.Background()
	usecases, _, log := newUsecasesAndLog(t)
	renamed := create(t, usecases, "batch").ID().String()

	var wg sync.WaitGroup
	results := make(chan error, 10)
	for i := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var err error
			if i == 0 {
				_, err = usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: owner, SystemUserID: renamed, Name: "same"})
			} else {
				_, err = usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, Name: "same"})
			}
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	succeeded := 0
	for err := range results {
		switch {
		case err == nil:
			succeeded++
		case !errors.Is(err, domain.ErrDuplicateName):
			t.Errorf("err = %v, want ErrDuplicateName", err)
		}
	}
	if succeeded != 1 {
		t.Errorf("%d requests took the name, want 1", succeeded)
	}
	recorded := 0
	for _, event := range log.Events() {
		if event.Action == "system_users:update" || (event.Action == "system_users:create" && event.Details["name"] == "same") {
			recorded++
		}
	}
	if recorded != 1 {
		t.Errorf("%d events recorded, want 1", recorded)
	}
}

func TestChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	usecases, c, log := newUsecasesAndLog(t)
	u := create(t, usecases, "batch", "https://a")
	id := u.ID().String()
	must := func(_ any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: owner, SystemUserID: id, Name: "renamed"}))
	must(usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: owner, SystemUserID: id, Name: "renamed"})) // unchanged: not recorded
	must(usecases.AddApplicationURLsUsecase.Run(ctx, app.AddApplicationURLsInput{Actor: admin, SystemUserID: id, ApplicationURLs: []string{"https://b"}}))
	must(usecases.AddApplicationURLsUsecase.Run(ctx, app.AddApplicationURLsInput{Actor: admin, SystemUserID: id, ApplicationURLs: []string{"https://b"}})) // unchanged
	must(usecases.RemoveApplicationURLsUsecase.Run(ctx, app.RemoveApplicationURLsInput{Actor: owner, SystemUserID: id, ApplicationURLs: []string{"https://a"}}))
	key := issue(t, usecases, id, app.IssueAccessKeyInput{ExpiresIn: ptr(int64(1)), ExpiresInUnit: ptr("day")})
	kid := key.AccessKey.ID().String()
	must(usecases.SetAccessKeyActiveUsecase.Run(ctx, app.SetAccessKeyActiveInput{Actor: owner, SystemUserID: id, AccessKeyID: kid, Active: ptr(false)}))
	must(usecases.SetAccessKeyActiveUsecase.Run(ctx, app.SetAccessKeyActiveInput{Actor: owner, SystemUserID: id, AccessKeyID: kid, Active: ptr(false)})) // unchanged
	must(usecases.SetAccessKeyActiveUsecase.Run(ctx, app.SetAccessKeyActiveInput{Actor: owner, SystemUserID: id, AccessKeyID: kid, Active: nil}))        // only reads

	// Refusals are recorded by the HTTP layer from the audit.Denial; here they record nothing.
	refusals := []struct {
		err    error
		action string
		target string
	}{
		{func() error {
			_, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: other, SystemUserID: id, Name: "x"})
			return err
		}(), "system_users:update", "system_users/" + id},
		{usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: other, SystemUserID: id}), "system_users:delete", "system_users/" + id},
		{func() error {
			_, err := usecases.IssueAccessKeyUsecase.Run(ctx, app.IssueAccessKeyInput{Actor: other, SystemUserID: id, Name: ptr("k")})
			return err
		}(), "access_keys:create", "-"},
		{usecases.RemoveAccessKeyUsecase.Run(ctx, app.RemoveAccessKeyInput{Actor: other, SystemUserID: id, AccessKeyID: kid}), "access_keys:delete", "access_keys/" + kid},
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

	if err := usecases.RemoveAccessKeyUsecase.Run(ctx, app.RemoveAccessKeyInput{Actor: owner, SystemUserID: id, AccessKeyID: kid}); err != nil {
		t.Fatal(err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: id}); err != nil {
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
