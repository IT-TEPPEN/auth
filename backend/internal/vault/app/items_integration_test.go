//go:build integration

package app_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
	"github.com/IT-TEPPEN/auth/internal/vault/infra"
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

// groups is the group context as vault sees it: group → account → role.
type groups map[string]map[int64]app.GroupRole

func (g groups) RoleOf(_ context.Context, groupID string, accountID int64) (app.GroupRole, bool, error) {
	people, found := g[groupID]
	return people[accountID], found, nil
}

func (g groups) GroupsOf(_ context.Context, accountID int64) ([]string, error) {
	var ids []string
	for id, people := range g {
		if people[accountID] != app.NotInGroup {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// alerts records what would be alerted, by item name.
type alerts map[string]domain.ExpiryState

func (a alerts) Alert(_ context.Context, item *domain.Item, state domain.ExpiryState) error {
	a[item.Name().String()] = state
	return nil
}

type itemsFixture struct {
	db         *database.DB
	items      *infra.PostgresItemRepository
	events     *auditEvents
	register   *app.RegisterItemUsecase
	list       *app.ListItemsUsecase
	get        *app.GetItemUsecase
	replace    *app.ReplaceSecretUsecase
	change     *app.ChangeItemUsecase
	setActive  *app.SetItemActiveUsecase
	delete     *app.DeleteItemUsecase
	hasItems   *app.HasGroupItemsUsecase
	suspendAll *app.SuspendGroupItemsUsecase
	share      *app.ShareItemUsecase
	unshare    *app.UnshareItemUsecase
}

func newItems(t *testing.T, g groups) *itemsFixture {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	masterKey := make([]byte, kms.DataKeySize)
	_, _ = rand.Read(masterKey)
	keys, err := local.New(masterKey)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := kms.NewEnvelope(keys)
	if err != nil {
		t.Fatal(err)
	}
	f := &itemsFixture{events: &auditEvents{}}
	f.db = database.NewDB(pool)
	items := infra.NewPostgresItemRepository(f.db, envelope, f.events)
	f.items = items
	// Each registration a minute later: the lists are oldest first.
	at := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	now := func() time.Time { at = at.Add(time.Minute); return at }
	f.register = app.NewRegisterItemUsecase(app.RegisterItemDeps{ItemRepository: items, GroupPort: g, SSHKeyCheckerPort: infra.NewCryptoSSHKeyChecker(), Now: now})
	f.list = app.NewListItemsUsecase(app.ListItemsDeps{ItemRepository: items, GroupPort: g})
	f.get = app.NewGetItemUsecase(app.GetItemDeps{ItemRepository: items, GroupPort: g})
	f.replace = app.NewReplaceSecretUsecase(app.ReplaceSecretDeps{ItemRepository: items, GroupPort: g, SSHKeyCheckerPort: infra.NewCryptoSSHKeyChecker(), Now: now})
	f.change = app.NewChangeItemUsecase(app.ChangeItemDeps{ItemRepository: items, GroupPort: g, Now: now})
	f.setActive = app.NewSetItemActiveUsecase(app.SetItemActiveDeps{ItemRepository: items, GroupPort: g, Now: now})
	f.delete = app.NewDeleteItemUsecase(app.DeleteItemDeps{ItemRepository: items, GroupPort: g})
	f.hasItems = app.NewHasGroupItemsUsecase(app.HasGroupItemsDeps{ItemRepository: items})
	f.suspendAll = app.NewSuspendGroupItemsUsecase(app.SuspendGroupItemsDeps{ItemRepository: items, Now: now})
	f.share = app.NewShareItemUsecase(app.ShareItemDeps{ItemRepository: items, GroupPort: g, Now: now})
	f.unshare = app.NewUnshareItemUsecase(app.UnshareItemDeps{ItemRepository: items, GroupPort: g, Now: now})
	return f
}

func input(group, name string) domain.ItemInput {
	return domain.ItemInput{GroupID: group, Kind: "generic", Name: name, Usage: "system", Secrets: map[string]string{"token": "s3cret-value"}}
}

func (f *itemsFixture) names(t *testing.T, actor principal.Principal, group string) string {
	t.Helper()
	out, err := f.list.Run(context.Background(), app.ListItemsInput{Actor: actor, GroupID: group})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, item := range out.Items {
		names = append(names, item.Name().String())
	}
	return fmt.Sprint(names)
}

func TestMembersRegisterAndSeeTheirGroupsItems(t *testing.T) {
	ctx := context.Background()
	f := newItems(t, groups{
		"group-a": {1: app.Manager, 2: app.Member},
		"group-b": {3: app.Manager},
	})
	member, other, admin := principaltest.User(2, false), principaltest.User(3, false), principaltest.User(9, true)

	a, err := f.register.Run(ctx, app.RegisterItemInput{Actor: member, Item: input("group-a", "a1")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.register.Run(ctx, app.RegisterItemInput{Actor: other, Item: input("group-b", "b1")}); err != nil {
		t.Fatal(err)
	}
	// Administrators register in any group that exists.
	if _, err := f.register.Run(ctx, app.RegisterItemInput{Actor: admin, Item: input("group-b", "b2")}); err != nil {
		t.Fatal(err)
	}

	var denial *audit.Denial
	if _, err := f.register.Run(ctx, app.RegisterItemInput{Actor: other, Item: input("group-a", "x")}); !errors.Is(err, app.ErrNotAllowedRegisterItem) || !errors.As(err, &denial) || denial.Target.ID != "group-a" {
		t.Errorf("outsider registers: %v", err)
	}
	if _, err := f.register.Run(ctx, app.RegisterItemInput{Actor: admin, Item: input("group-none", "x")}); !errors.Is(err, app.ErrGroupNotFound) {
		t.Errorf("no group: %v", err)
	}

	for _, tc := range []struct {
		actor principal.Principal
		group string
		want  string
	}{
		{member, "", "[a1]"}, {other, "", "[b1 b2]"}, {admin, "", "[a1 b1 b2]"},
		{member, "group-b", "[]"}, {admin, "group-b", "[b1 b2]"},
	} {
		if got := f.names(t, tc.actor, tc.group); got != tc.want {
			t.Errorf("%d lists %q: %s, want %s", tc.actor.AccountID(), tc.group, got, tc.want)
		}
	}

	if out, err := f.get.Run(ctx, app.GetItemInput{Actor: member, ItemID: a.Item.ID().String()}); err != nil || out.Item.Name().String() != "a1" {
		t.Errorf("member reads: %v", err)
	}
	if _, err := f.get.Run(ctx, app.GetItemInput{Actor: other, ItemID: a.Item.ID().String()}); !errors.Is(err, app.ErrNotAllowedReadItem) {
		t.Errorf("outsider reads: %v", err)
	}
	if _, err := f.get.Run(ctx, app.GetItemInput{Actor: admin, ItemID: "secret-none0001"}); !errors.Is(err, domain.ErrItemNotFound) {
		t.Errorf("missing item: %v", err)
	}

	created := f.events.events[0]
	if created.Action != "secrets:create" || created.Actor != audit.UserActor(2) || created.Target.ID != a.Item.ID().String() ||
		created.Details["group_id"] != "group-a" || len(f.events.events) != 3 {
		t.Errorf("events = %+v", f.events.events)
	}
	if all := fmt.Sprintf("%+v", f.events.events); strings.Contains(all, "s3cret-value") {
		t.Errorf("the secret is in %s", all)
	}
}

// Members put new versions of the secret; only managers change, suspend, resume and delete items
// (ADR-016 §4).
func TestMembersReplaceAndManagersManageItems(t *testing.T) {
	ctx := context.Background()
	f := newItems(t, groups{"group-a": {1: app.Manager, 2: app.Member}, "group-b": {3: app.Manager}})
	manager, member, other, admin := principaltest.User(1, false), principaltest.User(2, false), principaltest.User(3, false), principaltest.User(9, true)
	out, err := f.register.Run(ctx, app.RegisterItemInput{Actor: member, Item: input("group-a", "a1")})
	if err != nil {
		t.Fatal(err)
	}
	id := out.Item.ID().String()
	newSecret := map[string]string{"token": "v2"}

	replaced, err := f.replace.Run(ctx, app.ReplaceSecretInput{Actor: member, ItemID: id, Secrets: newSecret})
	if err != nil || replaced.Item.Version() != 2 {
		t.Fatalf("member replaces: %v", err)
	}
	if _, err := f.replace.Run(ctx, app.ReplaceSecretInput{Actor: other, ItemID: id, Secrets: newSecret}); !errors.Is(err, app.ErrNotAllowedReplaceSecret) {
		t.Errorf("outsider replaces: %v", err)
	}
	var invalid *domain.ValidationError
	if _, err := f.replace.Run(ctx, app.ReplaceSecretInput{Actor: member, ItemID: id, Secrets: map[string]string{}}); !errors.As(err, &invalid) {
		t.Errorf("no secret: %v", err)
	}

	for _, actor := range []principal.Principal{member, other} {
		if _, err := f.change.Run(ctx, app.ChangeItemInput{Actor: actor, ItemID: id, Usage: "shown"}); !errors.Is(err, app.ErrNotAllowedChangeItem) {
			t.Errorf("%d changes: %v", actor.AccountID(), err)
		}
		if _, err := f.setActive.Run(ctx, app.SetItemActiveInput{Actor: actor, ItemID: id}); !errors.Is(err, app.ErrNotAllowedChangeItem) {
			t.Errorf("%d suspends: %v", actor.AccountID(), err)
		}
		if err := f.delete.Run(ctx, app.DeleteItemInput{Actor: actor, ItemID: id}); !errors.Is(err, app.ErrNotAllowedChangeItem) {
			t.Errorf("%d deletes: %v", actor.AccountID(), err)
		}
	}
	if _, err := f.change.Run(ctx, app.ChangeItemInput{Actor: manager, ItemID: id, Usage: "every"}); !errors.As(err, &invalid) || invalid.Fields[0].Field != "usage" {
		t.Errorf("unknown usage: %v", err)
	}
	if changed, err := f.change.Run(ctx, app.ChangeItemInput{Actor: manager, ItemID: id, Usage: "shown"}); err != nil || changed.Item.Usage() != domain.UsageShown {
		t.Errorf("manager changes: %v", err)
	}
	if suspended, err := f.setActive.Run(ctx, app.SetItemActiveInput{Actor: manager, ItemID: id}); err != nil || suspended.Item.Status() != domain.StatusSuspended {
		t.Errorf("manager suspends: %v", err)
	}
	// A suspended item still takes a new version: the new secret is ready when it is resumed.
	if _, err := f.replace.Run(ctx, app.ReplaceSecretInput{Actor: member, ItemID: id, Secrets: newSecret}); err != nil {
		t.Errorf("replace a suspended item: %v", err)
	}
	if resumed, err := f.setActive.Run(ctx, app.SetItemActiveInput{Actor: admin, ItemID: id, Active: true}); err != nil || resumed.Item.Status() != domain.StatusActive {
		t.Errorf("admin resumes: %v", err)
	}
	if err := f.delete.Run(ctx, app.DeleteItemInput{Actor: manager, ItemID: id}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.get.Run(ctx, app.GetItemInput{Actor: admin, ItemID: id}); !errors.Is(err, domain.ErrItemNotFound) {
		t.Errorf("deleted item: %v", err)
	}

	var actions []string
	for _, e := range f.events.events {
		actions = append(actions, e.Action)
	}
	want := "[secrets:create secrets:replace secrets:update secrets:suspend secrets:replace secrets:resume secrets:delete]"
	if got := fmt.Sprint(actions); got != want {
		t.Errorf("audit = %s, want %s", got, want)
	}
}

// The items of groups whose only manager was forced out are suspended, by the administrator who did
// it, and none is deleted (ADR-016 §4).
func TestItemsOfGroupsLeftWithoutAManagerAreSuspended(t *testing.T) {
	ctx := context.Background()
	f := newItems(t, groups{"group-a": {1: app.Manager}, "group-b": {2: app.Manager}, "group-c": {3: app.Manager}})
	admin := principaltest.User(9, true)
	ids := map[string]string{}
	for _, tc := range []struct {
		actor       int64
		group, name string
	}{{1, "group-a", "a1"}, {1, "group-a", "a2"}, {2, "group-b", "b1"}, {3, "group-c", "c1"}} {
		out, err := f.register.Run(ctx, app.RegisterItemInput{Actor: principaltest.User(tc.actor, false), Item: input(tc.group, tc.name)})
		if err != nil {
			t.Fatal(err)
		}
		ids[tc.name] = out.Item.ID().String()
	}
	if _, err := f.setActive.Run(ctx, app.SetItemActiveInput{Actor: admin, ItemID: ids["a2"]}); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil

	out, err := f.suspendAll.Run(ctx, app.SuspendGroupItemsInput{Actor: admin, GroupIDs: []string{"group-a", "group-b"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(out.ItemIDs); got != fmt.Sprint([]string{ids["a1"], ids["b1"]}) {
		t.Errorf("suspended %s", got)
	}
	for name, want := range map[string]domain.Status{"a1": domain.StatusSuspended, "a2": domain.StatusSuspended, "b1": domain.StatusSuspended, "c1": domain.StatusActive} {
		if got, err := f.get.Run(ctx, app.GetItemInput{Actor: admin, ItemID: ids[name]}); err != nil || got.Item.Status() != want {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(f.events.events) != 2 || f.events.events[0].Action != "secrets:suspend" || f.events.events[0].Actor != audit.UserActor(9) {
		t.Errorf("events = %+v", f.events.events)
	}
	if _, err := f.suspendAll.Run(ctx, app.SuspendGroupItemsInput{Actor: principaltest.User(1, false), GroupIDs: []string{"group-c"}}); err == nil {
		t.Error("a person who is not an administrator suspended them")
	}

	for group, want := range map[string]bool{"group-a": true, "group-d": false} {
		if out, err := f.hasItems.Run(ctx, app.HasGroupItemsInput{GroupID: group}); err != nil || out.HasItems != want {
			t.Errorf("%s has items: %v %v", group, out.HasItems, err)
		}
	}
}

// The owning group's managers share an item; the other group's members then list and read it, and
// its managers, or the owner's, take it back (ADR-016 §7).
func TestManagersShareItemsWithOtherGroups(t *testing.T) {
	ctx := context.Background()
	f := newItems(t, groups{
		"group-a": {1: app.Manager, 2: app.Member},
		"group-b": {3: app.Manager, 4: app.Member},
		"group-c": {5: app.Manager},
	})
	ownerManager, ownerMember := principaltest.User(1, false), principaltest.User(2, false)
	otherManager, otherMember, outsider := principaltest.User(3, false), principaltest.User(4, false), principaltest.User(5, false)
	out, err := f.register.Run(ctx, app.RegisterItemInput{Actor: ownerMember, Item: input("group-a", "a1")})
	if err != nil {
		t.Fatal(err)
	}
	id := out.Item.ID().String()
	if _, err := f.register.Run(ctx, app.RegisterItemInput{Actor: otherManager, Item: input("group-b", "b1")}); err != nil {
		t.Fatal(err)
	}

	var denial *audit.Denial
	for _, actor := range []principal.Principal{ownerMember, otherManager} {
		if _, err := f.share.Run(ctx, app.ShareItemInput{Actor: actor, ItemID: id, GroupID: "group-b"}); !errors.Is(err, app.ErrNotAllowedShareItem) || !errors.As(err, &denial) {
			t.Errorf("%d shares: %v", actor.AccountID(), err)
		}
	}
	if _, err := f.share.Run(ctx, app.ShareItemInput{Actor: ownerManager, ItemID: id, GroupID: "group-none"}); !errors.Is(err, app.ErrGroupNotFound) {
		t.Errorf("no group: %v", err)
	}
	if _, err := f.share.Run(ctx, app.ShareItemInput{Actor: ownerManager, ItemID: id, GroupID: "group-a"}); !errors.Is(err, domain.ErrShareWithOwner) {
		t.Errorf("owner: %v", err)
	}
	until := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	shared, err := f.share.Run(ctx, app.ShareItemInput{Actor: ownerManager, ItemID: id, GroupID: "group-b", ExpiresAt: &until})
	if err != nil || len(shared.Item.Shares()) != 1 || !shared.Item.Shares()[0].ExpiresAt().Equal(until) {
		t.Fatalf("manager shares: %v", err)
	}

	if got := f.names(t, otherMember, "group-b"); got != "[a1 b1]" {
		t.Errorf("the other group lists %s", got)
	}
	if got := f.names(t, otherMember, ""); got != "[a1 b1]" {
		t.Errorf("the other member lists %s", got)
	}
	if _, err := f.get.Run(ctx, app.GetItemInput{Actor: otherMember, ItemID: id}); err != nil {
		t.Errorf("the other member reads: %v", err)
	}
	if _, err := f.get.Run(ctx, app.GetItemInput{Actor: outsider, ItemID: id}); !errors.Is(err, app.ErrNotAllowedReadItem) {
		t.Errorf("outsider reads: %v", err)
	}
	// Only the owner's managers change it: sharing gives the other group no say over the item.
	if _, err := f.replace.Run(ctx, app.ReplaceSecretInput{Actor: otherManager, ItemID: id, Secrets: map[string]string{"token": "x"}}); !errors.Is(err, app.ErrNotAllowedReplaceSecret) {
		t.Errorf("the other manager replaces: %v", err)
	}
	if has, err := f.hasItems.Run(ctx, app.HasGroupItemsInput{GroupID: "group-b"}); err != nil || !has.HasItems {
		t.Errorf("group-b has items: %v %v", has, err)
	}

	for _, actor := range []principal.Principal{otherMember, outsider} {
		if _, err := f.unshare.Run(ctx, app.UnshareItemInput{Actor: actor, ItemID: id, GroupID: "group-b"}); !errors.Is(err, app.ErrNotAllowedUnshareItem) {
			t.Errorf("%d unshares: %v", actor.AccountID(), err)
		}
	}
	// The other group's manager declines it.
	if out, err := f.unshare.Run(ctx, app.UnshareItemInput{Actor: otherManager, ItemID: id, GroupID: "group-b"}); err != nil || len(out.Item.Shares()) != 0 {
		t.Errorf("the other manager unshares: %v", err)
	}
	if _, err := f.unshare.Run(ctx, app.UnshareItemInput{Actor: ownerManager, ItemID: id, GroupID: "group-b"}); !errors.Is(err, domain.ErrShareNotFound) {
		t.Errorf("unshare twice: %v", err)
	}
	if got := f.names(t, otherMember, "group-b"); got != "[b1]" {
		t.Errorf("after unshare, the other group lists %s", got)
	}

	var actions []string
	for _, e := range f.events.events {
		actions = append(actions, e.Action)
	}
	if got := fmt.Sprint(actions); got != "[secrets:create secrets:create secrets:share secrets:unshare]" {
		t.Errorf("audit = %s", got)
	}
	if e := f.events.events[2]; e.Details["group_id"] != "group-b" || e.Details["expires_at"] != "2030-01-01T00:00:00Z" {
		t.Errorf("share event = %+v", e)
	}
}

// Once a day, one server alerts the items in use that need a new secret (ADR-016 §9).
func TestExpiringItemsAreAlertedOnceADay(t *testing.T) {
	ctx := context.Background()
	f := newItems(t, groups{"group-a": {1: app.Manager}})
	manager := principaltest.User(1, false)
	// The fixture registers items on 2027-01-01.
	expiring := func(name string, at time.Time) {
		in := input("group-a", name)
		in.ExpiresAt = &at
		if _, err := f.register.Run(ctx, app.RegisterItemInput{Actor: manager, Item: in}); err != nil {
			t.Fatal(err)
		}
	}
	day := 24 * time.Hour
	start := time.Date(2027, 1, 10, 1, 0, 0, 0, time.UTC)
	expiring("soon", start.Add(10*day))
	expiring("gone", start.Add(5*day))
	expiring("later", start.Add(60*day))
	expiring("stopped", start.Add(10*day))
	if _, err := f.register.Run(ctx, app.RegisterItemInput{Actor: manager, Item: input("group-a", "never")}); err != nil {
		t.Fatal(err)
	}
	out, _ := f.list.Run(ctx, app.ListItemsInput{Actor: manager, GroupID: "group-a"})
	for _, item := range out.Items {
		if item.Name().String() == "stopped" {
			if _, err := f.setActive.Run(ctx, app.SetItemActiveInput{Actor: manager, ItemID: item.ID().String()}); err != nil {
				t.Fatal(err)
			}
		}
	}

	now := start
	alerted := alerts{}
	alert := app.NewAlertExpiringItemsUsecase(app.AlertExpiringItemsDeps{
		ItemRepository: f.items, ExpiryNoticePort: infra.NewFixedExpiryNotice(), ExpiryAlertPort: alerted,
		DailyJobPort: infra.NewPostgresDailyJobs(f.db), Now: func() time.Time { return now },
	})
	run := func() alerts {
		t.Helper()
		clear(alerted)
		if err := alert.Run(ctx); err != nil {
			t.Fatal(err)
		}
		return alerts(maps.Clone(alerted))
	}
	if got := run(); fmt.Sprint(got) != fmt.Sprint(alerts{"gone": domain.ExpiryExpiring, "soon": domain.ExpiryExpiring}) {
		t.Errorf("the first run alerted %v", got)
	}
	now = start.Add(22 * time.Hour) // the same day
	if got := run(); len(got) != 0 {
		t.Errorf("a second run on the same day alerted %v", got)
	}
	now = start.Add(7 * day)
	if got := run(); fmt.Sprint(got) != fmt.Sprint(alerts{"gone": domain.ExpiryExpired, "soon": domain.ExpiryExpiring}) {
		t.Errorf("a week later %v", got)
	}

	// Servers that run at the same time alert once.
	now = start.Add(8 * day)
	var wg sync.WaitGroup
	var count atomic.Int32
	counting := countingAlerts{count: &count}
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			server := app.NewAlertExpiringItemsUsecase(app.AlertExpiringItemsDeps{
				ItemRepository: f.items, ExpiryNoticePort: infra.NewFixedExpiryNotice(), ExpiryAlertPort: counting,
				DailyJobPort: infra.NewPostgresDailyJobs(f.db), Now: func() time.Time { return start.Add(8 * day) },
			})
			if err := server.Run(ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if count.Load() != 2 {
		t.Errorf("4 servers alerted %d times", count.Load())
	}
}

type countingAlerts struct{ count *atomic.Int32 }

func (c countingAlerts) Alert(context.Context, *domain.Item, domain.ExpiryState) error {
	c.count.Add(1)
	return nil
}
