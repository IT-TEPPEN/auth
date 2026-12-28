//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// accounts are active unless listed as deactivated; IDs above 100 do not exist.
type accounts struct{ deactivated map[int64]bool }

func (a accounts) IsActive(_ context.Context, id int64) (bool, error) {
	return id <= 100 && !a.deactivated[id], nil
}

type appsFixture struct {
	events   *auditEvents
	now      time.Time
	apps     *infra.PostgresAppRepository
	accounts accounts
}

func newApps(t *testing.T) *appsFixture {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	f := &appsFixture{events: &auditEvents{}, now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), accounts: accounts{deactivated: map[int64]bool{}}}
	f.apps = infra.NewPostgresAppRepository(database.NewDB(pool), f.events)
	return f
}

func (f *appsFixture) clock() time.Time { return f.now }

func (f *appsFixture) create(t *testing.T, actor principal.Principal, name string) *domain.App {
	t.Helper()
	out, err := app.NewCreateAppUsecase(app.CreateAppDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.CreateAppInput{Actor: actor, Name: name, Description: name + "の説明"})
	if err != nil {
		t.Fatal(err)
	}
	return out.App
}

func (f *appsFixture) list(t *testing.T, actor principal.Principal) string {
	t.Helper()
	out, err := app.NewListAppsUsecase(app.ListAppsDeps{AppRepository: f.apps}).
		Run(context.Background(), app.ListAppsInput{Actor: actor})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, a := range out.Apps {
		names = append(names, a.Name().String())
	}
	return fmt.Sprint(names)
}

func (f *appsFixture) get(actor principal.Principal, id string) (*domain.App, error) {
	out, err := app.NewGetAppUsecase(app.GetAppDeps{AppRepository: f.apps}).
		Run(context.Background(), app.GetAppInput{Actor: actor, AppID: id})
	return out.App, err
}

func (f *appsFixture) change(actor principal.Principal, id string, version int64, change app.ChangeAppInput) (*domain.App, error) {
	change.Actor, change.AppID, change.Version = actor, id, version
	out, err := app.NewChangeAppUsecase(app.ChangeAppDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), change)
	return out.App, err
}

// ownersChange adds or removes an owner and shows the owners after it, ordered by ID.
type ownersChange func(actor principal.Principal, appID string, account int64) (string, error)

func (f *appsFixture) addOwner(actor principal.Principal, appID string, account int64) (string, error) {
	out, err := app.NewAddOwnerUsecase(app.AddOwnerDeps{AppRepository: f.apps, AccountStatusPort: f.accounts, Now: f.clock}).
		Run(context.Background(), app.AddOwnerInput{Actor: actor, AppID: appID, AccountID: account})
	if err != nil {
		return "", err
	}
	return ownerIDs(out.App), nil
}

func (f *appsFixture) removeOwner(actor principal.Principal, appID string, account int64) (string, error) {
	out, err := app.NewRemoveOwnerUsecase(app.RemoveOwnerDeps{AppRepository: f.apps, AccountStatusPort: f.accounts, Now: f.clock}).
		Run(context.Background(), app.RemoveOwnerInput{Actor: actor, AppID: appID, AccountID: account})
	if err != nil {
		return "", err
	}
	return ownerIDs(out.App), nil
}

func ownerIDs(a *domain.App) string {
	ids := []int64{}
	for _, owner := range a.Owners() {
		ids = append(ids, owner.Int64())
	}
	return fmt.Sprint(ids)
}

func (f *appsFixture) actions() []string {
	out := []string{}
	for _, e := range f.events.events {
		out = append(out, fmt.Sprintf("%s:%v", e.Action, e.Details["account_id"]))
	}
	return out
}

var (
	appCreator = principaltest.User(7, false)
	appOther   = principaltest.User(8, false)
	appAdmin   = principaltest.User(1, true)
)

func deniedAs(err error, action string) bool {
	var denial *audit.Denial
	return errors.As(err, &denial) && denial.Action == action
}

func TestCreateAppMakesTheCreatorItsOwner(t *testing.T) {
	f := newApps(t)
	created := f.create(t, appCreator, "経費")
	got, err := f.get(appCreator, created.ID().String())
	if err != nil || got.Name().String() != "経費" || got.Description().String() != "経費の説明" || ownerIDs(got) != "[7]" ||
		got.Version() != 1 || !got.CreatedAt().Equal(f.now) || !got.UpdatedAt().Equal(f.now) {
		t.Fatalf("app = %+v, err = %v", got, err)
	}
	if len(f.events.events) != 1 {
		t.Fatalf("events = %+v", f.events.events)
	}
	e := f.events.events[0]
	if e.Actor != audit.UserActor(7) || e.Action != "apps:create" || *e.Target != (audit.Target{Type: "apps", ID: created.ID().String()}) ||
		e.Details["name"] != "経費" || e.Result != audit.Success {
		t.Errorf("event = %+v", e)
	}
}

func TestCreateAppRefusals(t *testing.T) {
	f := newApps(t)
	_, err := app.NewCreateAppUsecase(app.CreateAppDeps{AppRepository: f.apps}).
		Run(context.Background(), app.CreateAppInput{Actor: appCreator, Name: ""})
	var invalid *validation.Error
	if !errors.As(err, &invalid) || len(invalid.Fields) != 1 || invalid.Fields[0].Field != "name" {
		t.Errorf("no name: err = %v", err)
	}
	// The ID of an app is not given to another one.
	a := f.create(t, appCreator, "経費")
	values := domain.AppValues{Name: domain.RestoreAppName("後から")}
	by, _ := domain.NewAccountID(8)
	again, _ := domain.NewApp(a.ID(), values, by, f.now)
	if err := f.apps.Create(context.Background(), again); !errors.Is(err, domain.ErrDuplicateAppID) {
		t.Errorf("reusing the ID: err = %v", err)
	}
	if got := f.list(t, appOther); got != "[]" {
		t.Errorf("other lists %s", got)
	}
}

func TestOnlyOwnersAndAdministratorsSeeAnApp(t *testing.T) {
	f := newApps(t)
	mine := f.create(t, appCreator, "経費")
	f.now = f.now.Add(time.Minute)
	f.create(t, appOther, "在庫")

	if got := f.list(t, appCreator); got != "[経費]" {
		t.Errorf("creator sees %s", got)
	}
	if got := f.list(t, appAdmin); got != "[経費 在庫]" {
		t.Errorf("admin sees %s", got)
	}
	if _, err := f.get(appOther, mine.ID().String()); !errors.Is(err, app.ErrNotAllowedReadApp) || !deniedAs(err, "apps:read") {
		t.Errorf("other: err = %v", err)
	}
	if _, err := f.get(appAdmin, mine.ID().String()); err != nil {
		t.Errorf("admin: err = %v", err)
	}
	for _, id := range []string{"app-nothere1", "api-selfauth", ""} {
		if _, err := f.get(appCreator, id); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("%q: err = %v", id, err)
		}
	}
}

func TestChangeApp(t *testing.T) {
	f := newApps(t)
	a := f.create(t, appCreator, "経費")
	f.events.events = nil
	id := a.ID().String()
	name := func(s string) app.ChangeAppInput { return app.ChangeAppInput{Name: &s} }

	if _, err := f.change(appOther, id, 1, name("x")); !errors.Is(err, app.ErrNotAllowedChangeApp) || !deniedAs(err, "apps:update") {
		t.Errorf("other: err = %v", err)
	}
	if _, err := f.change(appOther, id, 1, name("")); !errors.As(err, new(*validation.Error)) {
		t.Errorf("input errors come before the permission: err = %v", err)
	}
	if _, err := f.change(appCreator, "app-nothere1", 1, name("x")); !errors.Is(err, domain.ErrAppNotFound) {
		t.Errorf("unknown: err = %v", err)
	}
	f.now = f.now.Add(time.Hour)
	changed, err := f.change(appCreator, id, 1, name("経費精算"))
	if err != nil || changed.Version() != 2 || !changed.UpdatedAt().Equal(f.now) || changed.Description().String() != "経費の説明" {
		t.Fatalf("app = %+v, err = %v", changed, err)
	}
	if _, err := f.change(appAdmin, id, 1, name("古い版から")); !errors.Is(err, domain.ErrAppVersionConflict) {
		t.Errorf("old version: err = %v", err)
	}
	if _, err := f.change(appCreator, id, 2, name("経費精算")); err != nil {
		t.Errorf("no change: err = %v", err)
	}
	description := ""
	if _, err := f.change(appAdmin, id, 2, app.ChangeAppInput{Description: &description}); err != nil {
		t.Errorf("admin: err = %v", err)
	}
	url := "https://expenses.example.com"
	if _, err := f.change(appCreator, id, 3, app.ChangeAppInput{URL: &url}); err != nil {
		t.Errorf("URL: err = %v", err)
	}
	if got, _ := f.get(appCreator, id); got.Name().String() != "経費精算" || got.Description().String() != "" || got.URL().String() != url || got.Version() != 4 {
		t.Errorf("app = %+v", got)
	}
	if len(f.events.events) != 3 {
		t.Fatalf("events = %+v", f.events.events)
	}
	if e := f.events.events[0]; e.Action != "apps:update" || e.Actor != audit.UserActor(7) ||
		fmt.Sprint(e.Details) != "map[after:map[name:経費精算] before:map[name:経費]]" {
		t.Errorf("event = %+v", e)
	}
	if e := f.events.events[1]; e.Actor != audit.UserActor(1) ||
		fmt.Sprint(e.Details) != "map[after:map[description:] before:map[description:経費の説明]]" {
		t.Errorf("event = %+v", e)
	}
	if e := f.events.events[2]; fmt.Sprint(e.Details) != "map[after:map[url:https://expenses.example.com] before:map[url:]]" {
		t.Errorf("event = %+v", e)
	}
}

func TestOwnersChangeWhoOwnsAnApp(t *testing.T) {
	f := newApps(t)
	a := f.create(t, appCreator, "経費")
	f.events.events = nil
	id := a.ID().String()

	steps := []struct {
		run   ownersChange
		actor principal.Principal
		id    int64
		want  string
	}{
		{f.addOwner, appCreator, 9, "[7 9]"},
		{f.addOwner, appCreator, 9, "[7 9]"},
		{f.addOwner, appAdmin, 8, "[7 8 9]"},
		{f.removeOwner, appCreator, 7, "[8 9]"},
		{f.removeOwner, appOther, 9, "[8]"},
	}
	for i, step := range steps {
		got, err := step.run(step.actor, id, step.id)
		if err != nil || got != step.want {
			t.Fatalf("step %d: %s, err = %v", i, got, err)
		}
	}
	got, _ := f.get(appOther, id)
	if ownerIDs(got) != "[8]" || got.Version() != 1 {
		t.Errorf("stored: %s, version %d", ownerIDs(got), got.Version())
	}
	want := "[apps:add_owner:9 apps:add_owner:8 apps:remove_owner:7 apps:remove_owner:9]"
	if got := fmt.Sprint(f.actions()); got != want {
		t.Errorf("events = %s", got)
	}
	if got := f.list(t, appCreator); got != "[]" {
		t.Errorf("former owner lists %s", got)
	}
	// The former owner may not change the app any more.
	if _, err := f.addOwner(appCreator, id, 10); !errors.Is(err, app.ErrNotAllowedChangeApp) || !deniedAs(err, "apps:add_owner") {
		t.Errorf("former owner: err = %v", err)
	}
	var denial *audit.Denial
	if _, err := f.removeOwner(appCreator, id, 8); !errors.As(err, &denial) || denial.Action != "apps:remove_owner" ||
		fmt.Sprint(denial.Details) != "map[account_id:8]" {
		t.Errorf("former owner removing: err = %v", err)
	}
	for _, unknown := range []string{"app-nothere1", ""} {
		if _, err := f.addOwner(appCreator, unknown, 10); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("%q: err = %v", unknown, err)
		}
		if _, err := f.removeOwner(appCreator, unknown, 7); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("%q: err = %v", unknown, err)
		}
	}
}

func TestOnlyActiveAccountsBecomeOwners(t *testing.T) {
	f := newApps(t)
	a := f.create(t, appCreator, "経費")
	f.events.events = nil
	f.accounts.deactivated[8] = true
	for _, id := range []int64{8, 101, 0} {
		if _, err := f.addOwner(appCreator, a.ID().String(), id); !errors.Is(err, app.ErrAccountNotFound) {
			t.Errorf("account %d: err = %v", id, err)
		}
	}
	// Someone who may not change the app is refused before the account is looked up.
	if _, err := f.addOwner(appOther, a.ID().String(), 101); !errors.Is(err, app.ErrNotAllowedChangeApp) {
		t.Errorf("other: err = %v", err)
	}
	if len(f.events.events) != 0 {
		t.Errorf("events = %v", f.actions())
	}
}

func TestAnActiveOwnerIsLeft(t *testing.T) {
	f := newApps(t)
	id := f.create(t, appCreator, "経費").ID().String()
	if _, err := f.removeOwner(appCreator, id, 7); !errors.Is(err, domain.ErrLastOwner) {
		t.Errorf("last owner: err = %v", err)
	}
	if _, err := f.addOwner(appCreator, id, 8); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil
	// A deactivated owner stays an owner but does not count.
	f.accounts.deactivated[8] = true
	if _, err := f.removeOwner(appCreator, id, 7); !errors.Is(err, app.ErrNoActiveOwnerLeft) {
		t.Errorf("err = %v", err)
	}
	if got, _ := f.get(appCreator, id); ownerIDs(got) != "[7 8]" {
		t.Errorf("stored: %s", ownerIDs(got))
	}
	if len(f.events.events) != 0 {
		t.Errorf("events = %v", f.actions())
	}
	if got, err := f.removeOwner(appAdmin, id, 8); err != nil || got != "[7]" {
		t.Errorf("removing the deactivated owner: %s, err = %v", got, err)
	}
	for _, account := range []int64{9, 0, -1} {
		if _, err := f.removeOwner(appCreator, id, account); !errors.Is(err, domain.ErrNotOwner) {
			t.Errorf("account %d: err = %v", account, err)
		}
	}
}
