//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/audit/audittest"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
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
	usecases, c, log, _, _ := newUsecasesWithAccounts(t)
	return usecases, c, log
}

func newUsecasesWithAccounts(t *testing.T) (*systemUserUsecases, *clock, *audittest.Log, *fakeAccountStatus, *fakeAPIs) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	ctx := context.Background()
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	c := &clock{now: time.Now().Truncate(time.Microsecond)}
	db := database.NewDB(pool)
	log := &audittest.Log{}
	accountStatus := &fakeAccountStatus{deactivated: map[int64]bool{10: true}}
	repository := infra.NewPostgresSystemUserRepository(db, log)
	apis := &fakeAPIs{scopes: map[string][]app.APIScope{"app-a": {wikiRead, wikiWrite}}}
	usecases := &systemUserUsecases{
		ListSystemUsersUsecase: app.NewListSystemUsersUsecase(app.ListSystemUsersDeps{SystemUserRepository: repository, AppPort: apps}),
		GetSystemUserUsecase:   app.NewGetSystemUserUsecase(app.GetSystemUserDeps{SystemUserRepository: repository, AppPort: apps}),
		CreateSystemUserUsecase: app.NewCreateSystemUserUsecase(app.CreateSystemUserDeps{
			SystemUserRepository: repository, AppPort: apps, Now: c.Now,
		}),
		ChangeSystemUserUsecase: app.NewChangeSystemUserUsecase(app.ChangeSystemUserDeps{
			SystemUserRepository: repository, APIPort: apis, Now: c.Now,
		}),
		ListAssignableScopesUsecase: app.NewListAssignableScopesUsecase(app.ListAssignableScopesDeps{
			SystemUserRepository: repository, AppPort: apps, APIPort: apis,
		}),
		DescribeSystemUsersUsecase: app.NewDescribeSystemUsersUsecase(app.DescribeSystemUsersDeps{AppPort: apps, APIPort: apis}),
		DeleteSystemUserUsecase: app.NewDeleteSystemUserUsecase(app.DeleteSystemUserDeps{
			SystemUserRepository: repository, Now: c.Now,
		}),
		DeleteUnmanagedSystemUserInternalUsecase: app.NewDeleteUnmanagedSystemUserInternalUsecase(app.DeleteUnmanagedSystemUserInternalDeps{
			SystemUserRepository: repository, Now: c.Now,
		}),
		DeactivateUnmanagedSystemUserInternalUsecase: app.NewDeactivateUnmanagedSystemUserInternalUsecase(app.DeactivateUnmanagedSystemUserInternalDeps{
			SystemUserRepository: repository, Now: c.Now,
		}),
		AddManagerUsecase: app.NewAddManagerUsecase(app.AddManagerDeps{
			SystemUserRepository: repository, AccountStatusPort: accountStatus, Now: c.Now,
		}),
		RemoveManagerUsecase: app.NewRemoveManagerUsecase(app.RemoveManagerDeps{
			SystemUserRepository: repository, AccountStatusPort: accountStatus, Now: c.Now,
		}),
		ListSolelyManagedSystemUsersInternalUsecase: app.NewListSolelyManagedSystemUsersInternalUsecase(app.ListSolelyManagedSystemUsersInternalDeps{
			SystemUserRepository: repository, AccountStatusPort: accountStatus,
		}),
		RemoveManagerFromAllSystemUsersInternalUsecase: app.NewRemoveManagerFromAllSystemUsersInternalUsecase(app.RemoveManagerFromAllSystemUsersInternalDeps{
			SystemUserRepository: repository, Now: c.Now,
		}),
	}
	return usecases, c, log, accountStatus, apis
}

// systemUserUsecases are the use cases under test, sharing one repository and clock as in cmd/server.
type systemUserUsecases struct {
	ListSystemUsersUsecase  *app.ListSystemUsersUsecase
	GetSystemUserUsecase    *app.GetSystemUserUsecase
	CreateSystemUserUsecase *app.CreateSystemUserUsecase
	ChangeSystemUserUsecase *app.ChangeSystemUserUsecase
	DeleteSystemUserUsecase *app.DeleteSystemUserUsecase
	AddManagerUsecase       *app.AddManagerUsecase
	RemoveManagerUsecase    *app.RemoveManagerUsecase
	// For the answers and the choice of scopes.
	ListAssignableScopesUsecase *app.ListAssignableScopesUsecase
	DescribeSystemUsersUsecase  *app.DescribeSystemUsersUsecase
	// Called by other contexts, not by the HTTP API.
	DeactivateUnmanagedSystemUserInternalUsecase   *app.DeactivateUnmanagedSystemUserInternalUsecase
	DeleteUnmanagedSystemUserInternalUsecase       *app.DeleteUnmanagedSystemUserInternalUsecase
	ListSolelyManagedSystemUsersInternalUsecase    *app.ListSolelyManagedSystemUsersInternalUsecase
	RemoveManagerFromAllSystemUsersInternalUsecase *app.RemoveManagerFromAllSystemUsersInternalUsecase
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

// fakeAPIs stands in for the client context: the scopes each app may use for system users now.
type fakeAPIs struct {
	mu     sync.Mutex
	scopes map[string][]app.APIScope
}

var (
	wikiRead  = app.APIScope{APIID: "api-wiki", APIName: "社内 Wiki", Scope: "pages:read", Description: "ページを読む"}
	wikiWrite = app.APIScope{APIID: "api-wiki", APIName: "社内 Wiki", Scope: "pages:write", Description: "ページを書く"}
)

func (a *fakeAPIs) ScopesForSystemUsers(_ context.Context, appID string) ([]app.APIScope, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.scopes[appID]), nil
}

func (a *fakeAPIs) Names(context.Context) (map[string]string, error) {
	return map[string]string{"api-wiki": "社内 Wiki"}, nil
}

// revoke takes the scope away from what app may use, as when its grant is revoked.
func (a *fakeAPIs) revoke(appID string, scope app.APIScope) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.scopes[appID] = slices.DeleteFunc(slices.Clone(a.scopes[appID]), func(s app.APIScope) bool { return s == scope })
}

// fakeApps stands in for the client context: owner (7) owns every app, other (8) app-b too; only app-pending is not approved.
type fakeApps map[string]app.App

func (a fakeApps) Find(_ context.Context, appID string) (app.App, bool, error) {
	found, ok := a[appID]
	return found, ok, nil
}

var apps = fakeApps{
	"app-a":       {Name: "経費精算", Owners: []int64{7}, Approved: true},
	"app-b":       {Name: "監視", Owners: []int64{7, 8}, Approved: true},
	"app-pending": {Name: "申し込み中", Owners: []int64{7}, Approved: false},
}

func ptr[T any](v T) *T { return &v }

// create creates a system user of app-a as its owner.
func create(t *testing.T, usecases *systemUserUsecases, name string) *domain.SystemUser {
	t.Helper()
	d, err := usecases.CreateSystemUserUsecase.Run(context.Background(), app.CreateSystemUserInput{Actor: owner, AppID: "app-a", Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return d.SystemUser
}

func get(t *testing.T, usecases *systemUserUsecases, id string) *domain.SystemUser {
	t.Helper()
	d, err := usecases.GetSystemUserUsecase.Run(context.Background(), app.GetSystemUserInput{Actor: admin, SystemUserID: id})
	if err != nil {
		t.Fatal(err)
	}
	return d.SystemUser
}

// rename renames the system user as actor, based on the version stored now.
func rename(t *testing.T, usecases *systemUserUsecases, actor principal.Principal, id, name string) error {
	t.Helper()
	_, err := usecases.ChangeSystemUserUsecase.Run(context.Background(), app.ChangeSystemUserInput{
		Actor: actor, SystemUserID: id, Version: get(t, usecases, id).Version(), Name: &name,
	})
	return err
}

func TestCreateAndReadBack(t *testing.T) {
	usecases, _ := newUsecases(t)
	u := create(t, usecases, "batch")

	g := get(t, usecases, u.ID().String())
	if g.App().String() != "app-a" || g.Name().String() != "batch" || g.Owner().Int64() != 7 || !g.IsActive() || g.IsDeleted() ||
		g.Version() != 1 || !slices.Equal(managerIDs(g), []int64{7}) || !g.CreatedAt().Equal(u.CreatedAt()) || !g.UpdatedAt().Equal(u.CreatedAt()) {
		t.Errorf("read back %+v", g)
	}
}

// Only an owner of an approved app creates its system users (ADR-026).
func TestOnlyAnOwnerOfAnApprovedAppCreates(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	cases := []struct {
		name  string
		input app.CreateSystemUserInput
		want  error
	}{
		{"not an owner", app.CreateSystemUserInput{Actor: other, AppID: "app-a", Name: "x"}, app.ErrNotAllowedCreate},
		{"an admin who is not an owner", app.CreateSystemUserInput{Actor: admin, AppID: "app-a", Name: "x"}, app.ErrNotAllowedCreate},
		{"not approved", app.CreateSystemUserInput{Actor: owner, AppID: "app-pending", Name: "x"}, app.ErrAppNotApproved},
		{"unknown app", app.CreateSystemUserInput{Actor: owner, AppID: "app-nothere", Name: "x"}, app.ErrAppNotFound},
	}
	for _, c := range cases {
		if _, err := usecases.CreateSystemUserUsecase.Run(ctx, c.input); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
	for field, input := range map[string]app.CreateSystemUserInput{
		"app_id": {Actor: owner, Name: "x"},
		"name":   {Actor: owner, AppID: "app-a"},
	} {
		_, err := usecases.CreateSystemUserUsecase.Run(ctx, input)
		if v := new(validation.Error); !errors.As(err, &v) || len(v.Fields) != 1 || v.Fields[0].Field != field {
			t.Errorf("no %s: %v", field, err)
		}
	}
	// The not-an-owner refusal is a denial the HTTP layer records, with the app it was for.
	_, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: other, AppID: "app-a", Name: "x"})
	d := new(audit.Denial)
	if !errors.As(err, &d) || d.Action != "system_users:create" || d.Target != nil || d.Details["app_id"] != "app-a" {
		t.Errorf("denial = %+v (%v)", d, err)
	}
	// Another owner of an app creates too.
	if _, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: other, AppID: "app-b", Name: "x"}); err != nil {
		t.Errorf("a second owner: %v", err)
	}
	if listed, _ := usecases.ListSystemUsersUsecase.Run(ctx, app.ListSystemUsersInput{Actor: admin, Active: domain.Both.String(), Deleted: domain.Both.String()}); len(listed.SystemUsers) != 1 {
		t.Errorf("%d system users, want only the second owner's", len(listed.SystemUsers))
	}
}

// A name is unique among the live system users of one app.
func TestNamesAreUniqueInAnApp(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	a := create(t, usecases, "a")
	create(t, usecases, "b")

	if _, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, AppID: "app-a", Name: "a"}); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Create with a taken name: %v", err)
	}
	if _, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, AppID: "app-b", Name: "a"}); err != nil {
		t.Errorf("the same name in another app: %v", err)
	}
	if err := rename(t, usecases, owner, a.ID().String(), "b"); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Rename to a taken name: %v", err)
	}
	if err := rename(t, usecases, owner, a.ID().String(), "a"); err != nil {
		t.Errorf("Rename to its own name: %v", err)
	}
	// A deleted system user frees its name.
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: a.ID().String()}); err != nil {
		t.Fatal(err)
	}
	if _, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, AppID: "app-a", Name: "a"}); err != nil {
		t.Errorf("Create with a deleted system user's name: %v", err)
	}
}

func TestOnlyAdminOrManagerMayChange(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	id := create(t, usecases, "batch").ID().String()

	if err := rename(t, usecases, other, id, "x"); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("Change: %v", err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: other, SystemUserID: id}); !errors.Is(err, app.ErrNotAllowedDelete) {
		t.Errorf("Delete: %v", err)
	}
	if err := rename(t, usecases, admin, id, "renamed"); err != nil {
		t.Errorf("admin Change: %v", err)
	}
}

// A change is based on the version the person read: a change made in between is not overwritten.
func TestChangeIsBasedOnTheVersionRead(t *testing.T) {
	ctx := context.Background()
	usecases, c := newUsecases(t)
	id := create(t, usecases, "batch").ID().String()
	c.Add(time.Hour)

	changed, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{
		Actor: owner, SystemUserID: id, Version: 1, Name: ptr("renamed"), Active: ptr(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	g := get(t, usecases, id)
	if g.Name().String() != "renamed" || g.IsActive() || g.Version() != 2 || changed.SystemUser.Version() != 2 || !g.UpdatedAt().Equal(c.Now()) {
		t.Errorf("stored %+v", g)
	}
	if _, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: 1, Active: ptr(true)}); !errors.Is(err, domain.ErrVersionConflict) {
		t.Errorf("an old version: %v", err)
	}
	// Nothing to change keeps the version.
	if d, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: 2, Name: ptr("renamed")}); err != nil || d.SystemUser.Version() != 2 {
		t.Errorf("no change: %v", err)
	}
}

func TestDeletedSystemUser(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	id := create(t, usecases, "batch").ID().String()
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: id}); err != nil {
		t.Fatal(err)
	}

	g := get(t, usecases, id)
	if !g.IsDeleted() || g.IsActive() {
		t.Errorf("Get = %+v", g)
	}
	if _, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: g.Version(), Name: ptr("x")}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Change: %v", err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: id}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Delete twice: %v", err)
	}
	for _, unknown := range []string{"sysuser-99999999", "malformed"} {
		if _, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{Actor: admin, SystemUserID: unknown}); !errors.Is(err, app.ErrNotFound) {
			t.Errorf("Get %s: %v", unknown, err)
		}
	}
}

// Lists are oldest first.
func TestList(t *testing.T) {
	ctx := context.Background()
	usecases, c := newUsecases(t)
	later := func(name string) *domain.SystemUser {
		c.Add(-time.Second) // older than the one made before, so that ID order would not do
		return create(t, usecases, name)
	}
	c.Add(time.Hour)
	later("a")
	b := later("b")
	stopped := later("stopped")
	c.Add(-time.Second)
	if _, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, AppID: "app-b", Name: "c"}); err != nil {
		t.Fatal(err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: b.ID().String()}); err != nil {
		t.Fatal(err)
	}
	if err := usecases.DeactivateUnmanagedSystemUserInternalUsecase.Run(ctx, app.DeactivateUnmanagedSystemUserInternalInput{ActorID: admin.AccountID(), SystemUserID: stopped.ID().String()}); err != nil {
		t.Fatal(err)
	}

	listed := func(input app.ListSystemUsersInput) string {
		t.Helper()
		output, err := usecases.ListSystemUsersUsecase.Run(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(names(output.SystemUsers))
	}
	for _, tc := range []struct {
		name  string
		input app.ListSystemUsersInput
		want  string
	}{
		{"app-a, not deleted", app.ListSystemUsersInput{Actor: admin, AppID: ptr("app-a"), Active: domain.Both.String(), Deleted: domain.No.String()}, "[stopped a]"},
		{"app-a, active", app.ListSystemUsersInput{Actor: admin, AppID: ptr("app-a"), Active: domain.Yes.String(), Deleted: domain.No.String()}, "[a]"},
		{"app-a, deleted", app.ListSystemUsersInput{Actor: admin, AppID: ptr("app-a"), Active: domain.Both.String(), Deleted: domain.Yes.String()}, "[b]"},
		{"app-b", app.ListSystemUsersInput{Actor: admin, AppID: ptr("app-b"), Active: domain.Both.String(), Deleted: domain.Both.String()}, "[c]"},
		{"all", app.ListSystemUsersInput{Actor: admin, Active: domain.Both.String(), Deleted: domain.Both.String()}, "[c stopped b a]"},
		{"empty app ID", app.ListSystemUsersInput{Actor: admin, AppID: ptr(""), Active: domain.Both.String(), Deleted: domain.Both.String()}, "[]"},
	} {
		if got := listed(tc.input); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

// Of changes based on the same version, one is stored and the others get ErrVersionConflict.
func TestOnlyOneOfConcurrentChangesWins(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	id := create(t, usecases, "batch").ID().String()

	var wg sync.WaitGroup
	results := make(chan error, 10)
	for i := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: id, Version: 1, Name: ptr(fmt.Sprintf("name-%d", i))})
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
		case !errors.Is(err, domain.ErrVersionConflict):
			t.Errorf("err = %v, want ErrVersionConflict", err)
		}
	}
	if g := get(t, usecases, id); succeeded != 1 || g.Version() != 2 {
		t.Errorf("%d changes succeeded, version %d", succeeded, g.Version())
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
		_, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: other, SystemUserID: systemUserID, Version: 99, Name: &tooLong})
		if err == nil || err.Error() != "systemuser.ChangeSystemUserUsecase.Run: "+want.Error() {
			t.Errorf("Change %s: %v, want %v", systemUserID, err, want)
		}
	}
	_, err := usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: other, AppID: "app-nothere", Name: tooLong})
	if err == nil || err.Error() != "systemuser.CreateSystemUserUsecase.Run: "+want.Error() {
		t.Errorf("Create: %v, want %v", err, want)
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
				_, err = usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: owner, SystemUserID: renamed, Version: 1, Name: ptr("same")})
			} else {
				_, err = usecases.CreateSystemUserUsecase.Run(ctx, app.CreateSystemUserInput{Actor: owner, AppID: "app-a", Name: "same"})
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
	usecases, _, log := newUsecasesAndLog(t)
	id := create(t, usecases, "batch").ID().String()
	change := func(actor principal.Principal, version int64, name *string, active *bool) {
		t.Helper()
		if _, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: actor, SystemUserID: id, Version: version, Name: name, Active: active}); err != nil {
			t.Fatal(err)
		}
	}
	change(owner, 1, ptr("renamed"), nil)
	change(owner, 2, ptr("renamed"), ptr(true)) // unchanged: not recorded
	change(admin, 2, nil, ptr(false))
	change(owner, 3, ptr("again"), ptr(true))

	// Refusals are recorded by the HTTP layer from the audit.Denial; here they record nothing.
	refusals := []struct {
		err    error
		action string
	}{
		{func() error {
			_, err := usecases.ChangeSystemUserUsecase.Run(ctx, app.ChangeSystemUserInput{Actor: other, SystemUserID: id, Version: 4, Name: ptr("x")})
			return err
		}(), "system_users:update"},
		{usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: other, SystemUserID: id}), "system_users:delete"},
	}
	for _, r := range refusals {
		d := new(audit.Denial)
		if !errors.As(r.err, &d) {
			t.Errorf("%s: err = %v", r.action, r.err)
			continue
		}
		if d.Action != r.action || d.Target == nil || d.Target.Type != "system_users" || d.Target.ID != id || d.Event(audit.UserActor(8)).Validate() != nil {
			t.Errorf("denial = %+v, want %s", d, r.action)
		}
	}

	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: id}); err != nil {
		t.Fatal(err)
	}

	want := fmt.Sprintf(`user/7 system_users:create system_users/%[1]s success
user/7 system_users:update system_users/%[1]s success
user/9 system_users:deactivate system_users/%[1]s success
user/7 system_users:update system_users/%[1]s success
user/7 system_users:reactivate system_users/%[1]s success
user/7 system_users:delete system_users/%[1]s success`, id)
	if got := log.Summary(); got != want {
		t.Errorf("audit log:\n%s\nwant:\n%s", got, want)
	}
	wantDetails := `map[app_id:app-a name:batch]
map[after:map[name:renamed] before:map[name:batch]]
map[after:map[is_active:false] before:map[is_active:true]]
map[after:map[name:again] before:map[name:renamed]]
map[after:map[is_active:true] before:map[is_active:false]]
map[name:again]`
	if got := log.Details(); got != wantDetails {
		t.Errorf("details:\n%s\nwant:\n%s", got, wantDetails)
	}
}
