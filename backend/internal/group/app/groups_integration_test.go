//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/app"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/group/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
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

type auditEvents struct{ events []audit.Event }

func (a *auditEvents) Record(_ context.Context, e audit.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	a.events = append(a.events, e)
	return nil
}

// secretItems stands in for the vault context: the groups that own items.
type secretItems map[string]bool

func (s secretItems) HasItems(_ context.Context, groupID string) (bool, error) {
	return s[groupID], nil
}

type groupsFixture struct {
	items  secretItems
	events *auditEvents
	now    time.Time
	groups *infra.PostgresGroupRepository
}

func newGroups(t *testing.T) *groupsFixture {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	f := &groupsFixture{items: secretItems{}, events: &auditEvents{}, now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
	f.groups = infra.NewPostgresGroupRepository(database.NewDB(pool), f.events)
	return f
}

func (f *groupsFixture) clock() time.Time { return f.now }

func (f *groupsFixture) create(t *testing.T, actor principal.Principal, name string) *domain.Group {
	t.Helper()
	out, err := app.NewCreateGroupUsecase(app.CreateGroupDeps{GroupRepository: f.groups, Now: f.clock}).
		Run(context.Background(), app.CreateGroupInput{Actor: actor, Group: domain.GroupInput{Name: name}})
	if err != nil {
		t.Fatal(err)
	}
	return out.Group
}

func (f *groupsFixture) list(t *testing.T, actor principal.Principal) []string {
	t.Helper()
	out, err := app.NewListGroupsUsecase(app.ListGroupsDeps{GroupRepository: f.groups}).
		Run(context.Background(), app.ListGroupsInput{Actor: actor})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, g := range out.Groups {
		names = append(names, g.Name().String())
	}
	return names
}

func (f *groupsFixture) get(actor principal.Principal, id string) (*domain.Group, error) {
	out, err := app.NewGetGroupUsecase(app.GetGroupDeps{GroupRepository: f.groups}).
		Run(context.Background(), app.GetGroupInput{Actor: actor, GroupID: id})
	return out.Group, err
}

func (f *groupsFixture) rename(actor principal.Principal, id string, version int64, name string) (*domain.Group, error) {
	out, err := app.NewChangeGroupUsecase(app.ChangeGroupDeps{GroupRepository: f.groups, Now: f.clock}).
		Run(context.Background(), app.ChangeGroupInput{Actor: actor, GroupID: id, Version: version, Change: domain.GroupChangeInput{Name: &name}})
	return out.Group, err
}

func (f *groupsFixture) delete(actor principal.Principal, id string) error {
	return app.NewDeleteGroupUsecase(app.DeleteGroupDeps{GroupRepository: f.groups, SecretItemsPort: f.items, Now: f.clock}).
		Run(context.Background(), app.DeleteGroupInput{Actor: actor, GroupID: id})
}

var (
	creator = principaltest.User(7, false)
	other   = principaltest.User(8, false)
	admin   = principaltest.User(1, true)
)

func denied(err error, action string) bool {
	var denial *audit.Denial
	return errors.As(err, &denial) && denial.Action == action
}

func TestCreateGroupMakesTheCreatorItsManager(t *testing.T) {
	f := newGroups(t)
	created := f.create(t, creator, "決済チーム")
	got, err := f.get(creator, created.ID().String())
	if err != nil || got.Name().String() != "決済チーム" || !got.IsManager(created.Managers()[0]) || len(got.Managers()) != 1 ||
		got.Managers()[0].Int64() != 7 || got.Version() != 1 || !got.CreatedAt().Equal(f.now) {
		t.Fatalf("group = %+v, err = %v", got, err)
	}
	if len(f.events.events) != 1 {
		t.Fatalf("events = %+v", f.events.events)
	}
	e := f.events.events[0]
	if e.Actor != audit.UserActor(7) || e.Action != "groups:create" || e.Target.ID != created.ID().String() || e.Details["name"] != "決済チーム" {
		t.Errorf("event = %+v", e)
	}
}

func TestOnlyMembersAndAdministratorsSeeAGroup(t *testing.T) {
	f := newGroups(t)
	mine := f.create(t, creator, "決済チーム")
	f.now = f.now.Add(time.Minute)
	f.create(t, other, "在庫チーム")

	if got := fmt.Sprint(f.list(t, creator)); got != "[決済チーム]" {
		t.Errorf("creator sees %s", got)
	}
	if got := fmt.Sprint(f.list(t, admin)); got != "[決済チーム 在庫チーム]" {
		t.Errorf("admin sees %s", got)
	}
	if _, err := f.get(other, mine.ID().String()); !errors.Is(err, app.ErrNotAllowedReadGroup) || !denied(err, "groups:read") {
		t.Errorf("other: err = %v", err)
	}
	if _, err := f.get(admin, mine.ID().String()); err != nil {
		t.Errorf("admin: err = %v", err)
	}
	if _, err := f.get(creator, "group-nothere1"); !errors.Is(err, domain.ErrGroupNotFound) {
		t.Errorf("unknown: err = %v", err)
	}
}

func TestChangeGroup(t *testing.T) {
	f := newGroups(t)
	g := f.create(t, creator, "決済チーム")
	f.events.events = nil
	id := g.ID().String()

	if _, err := f.rename(other, id, 1, "x"); !errors.Is(err, app.ErrNotAllowedChangeGroup) || !denied(err, "groups:update") {
		t.Errorf("other: err = %v", err)
	}
	f.now = f.now.Add(time.Hour)
	changed, err := f.rename(creator, id, 1, "決済基盤チーム")
	if err != nil || changed.Version() != 2 || !changed.UpdatedAt().Equal(f.now) {
		t.Fatalf("group = %+v, err = %v", changed, err)
	}
	if _, err := f.rename(admin, id, 1, "古い版から"); !errors.Is(err, domain.ErrVersionConflict) {
		t.Errorf("old version: err = %v", err)
	}
	if _, err := f.rename(admin, id, 2, "管理者が直す"); err != nil {
		t.Errorf("admin: err = %v", err)
	}
	if got, _ := f.get(creator, id); got.Name().String() != "管理者が直す" || got.Version() != 3 {
		t.Errorf("group = %+v", got)
	}
	if len(f.events.events) != 2 {
		t.Fatalf("events = %+v", f.events.events)
	}
	e := f.events.events[0]
	if e.Action != "groups:update" || e.Actor != audit.UserActor(7) ||
		fmt.Sprint(e.Details) != "map[after:map[name:決済基盤チーム] before:map[name:決済チーム]]" {
		t.Errorf("event = %+v", e)
	}
}

func TestDeleteGroupKeepsItsID(t *testing.T) {
	f := newGroups(t)
	g := f.create(t, creator, "決済チーム")
	f.events.events = nil
	id := g.ID().String()

	if err := f.delete(other, id); !errors.Is(err, app.ErrNotAllowedDeleteGroup) || !denied(err, "groups:delete") {
		t.Errorf("other: err = %v", err)
	}
	// A group that owns secret items stays (ADR-016 §4).
	f.items[id] = true
	if err := f.delete(creator, id); !errors.Is(err, app.ErrGroupHasItems) {
		t.Errorf("with items: err = %v", err)
	}
	f.items[id] = false
	if err := f.delete(creator, id); err != nil {
		t.Fatal(err)
	}
	if _, err := f.get(creator, id); !errors.Is(err, domain.ErrGroupNotFound) {
		t.Errorf("deleted: err = %v", err)
	}
	if got := f.list(t, creator); len(got) != 0 {
		t.Errorf("list = %v", got)
	}
	if err := f.delete(creator, id); !errors.Is(err, domain.ErrGroupNotFound) {
		t.Errorf("deleting again: err = %v", err)
	}
	if len(f.events.events) != 1 || f.events.events[0].Action != "groups:delete" || f.events.events[0].Details["name"] != "決済チーム" {
		t.Errorf("events = %+v", f.events.events)
	}

	// The ID of a deleted group is not given to a new one.
	values, _ := domain.ValidateGroup(domain.GroupInput{Name: "後から"})
	by, _ := domain.NewAccountID(7)
	again, _ := domain.NewGroup(g.ID(), values, by, f.now)
	if err := f.groups.Create(context.Background(), again); !errors.Is(err, domain.ErrDuplicateGroupID) {
		t.Errorf("reusing the ID: err = %v", err)
	}
}
