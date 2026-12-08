//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/organization/app"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/organization/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/audit/audittest"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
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

// noMembers stands in for the account context.
type noMembers struct{}

func (noMembers) Members(context.Context, int64) ([]app.Member, error) { return nil, nil }

var admin = principaltest.User(1, true)

func newService(t *testing.T) *app.Service {
	t.Helper()
	svc, _ := newServiceAndDB(t)
	return svc
}

func newServiceAndDB(t *testing.T) (*app.Service, *database.DB) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	db := database.NewDB(pool)
	return app.NewService(app.Deps{
		Tx: db, Audit: &audittest.Log{}, Locker: db, Organizations: infra.NewOrganizations(db), History: infra.NewNames(db), Members: noMembers{},
	}), db
}

func TestChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	db := database.NewDB(pool)
	log := &audittest.Log{}
	svc := app.NewService(app.Deps{
		Tx: db, Audit: log, Locker: db, Organizations: infra.NewOrganizations(db), History: infra.NewNames(db), Members: noMembers{},
	})
	root := add(t, svc, "部", nil)
	section := add(t, svc, "課", root)
	// A refused change records nothing here: the HTTP layer records the refusal (audit.Denial).
	if err := svc.Remove(ctx, principaltest.User(2, false), section.ID().Int64()); !errors.Is(err, app.ErrNotAllowedRemove) {
		t.Fatalf("err = %v", err)
	} else if d := new(audit.Denial); !errors.As(err, &d) || d.Action != "organizations:delete" ||
		*d.Target != (audit.Target{Type: "organizations", ID: fmt.Sprint(section.ID().Int64())}) {
		t.Errorf("denial = %+v", d)
	}
	// A failed change records nothing either.
	if err := svc.Remove(ctx, admin, root.ID().Int64()); !errors.Is(err, domain.ErrHasChildren) {
		t.Fatalf("err = %v", err)
	}
	if err := svc.Remove(ctx, admin, section.ID().Int64()); err != nil {
		t.Fatal(err)
	}
	r, sec := root.ID().Int64(), section.ID().Int64()
	want := fmt.Sprintf("user/1 organizations:create organizations/%d success\n"+
		"user/1 organizations:create organizations/%d success\n"+
		"user/1 organizations:delete organizations/%d success", r, sec, sec)
	if got := log.Summary(); got != want {
		t.Errorf("audit log:\n%s\nwant:\n%s", got, want)
	}
	if got, want := log.Details(), fmt.Sprintf("map[name:部 parent_id:<nil>]\nmap[name:課 parent_id:%d]\nmap[name:課]", r); got != want {
		t.Errorf("details:\n%s\nwant:\n%s", got, want)
	}
}

func add(t *testing.T, svc *app.Service, name string, parent *domain.Organization) *domain.Organization {
	t.Helper()
	var p *int64
	if parent != nil {
		id := parent.ID().Int64()
		p = &id
	}
	o, err := svc.Add(context.Background(), admin, name, p)
	if err != nil {
		t.Fatalf("Add(%s): %v", name, err)
	}
	return o
}

func ids(orgs []*domain.Organization) []int64 {
	out := make([]int64, len(orgs))
	for i, o := range orgs {
		out[i] = o.ID().Int64()
	}
	return out
}

func TestTreeAndRemoval(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	root := add(t, svc, "部", nil)
	section := add(t, svc, "課", root)
	team := add(t, svc, "チーム", section)

	parents, err := svc.Parents(ctx, team.ID().Int64())
	if err != nil || fmt.Sprint(ids(parents)) != fmt.Sprint([]int64{root.ID().Int64(), section.ID().Int64(), team.ID().Int64()}) {
		t.Errorf("Parents = %v, %v", ids(parents), err)
	}
	children, err := svc.Children(ctx, root.ID().Int64())
	if err != nil || len(children) != 3 {
		t.Errorf("Children = %v, %v", ids(children), err)
	}

	if err := svc.Remove(ctx, admin, section.ID().Int64()); !errors.Is(err, domain.ErrHasChildren) {
		t.Fatalf("removing a parent: %v", err)
	}
	if err := svc.Remove(ctx, admin, team.ID().Int64()); err != nil {
		t.Fatal(err)
	}
	// Unlike the Python version, deleted children no longer block the removal of their parent.
	if err := svc.Remove(ctx, admin, section.ID().Int64()); err != nil {
		t.Errorf("removing a parent whose children are deleted: %v", err)
	}
	if _, err := svc.Parents(ctx, team.ID().Int64()); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Parents of a deleted organization: %v", err)
	}
	list, _ := svc.List(ctx)
	if fmt.Sprint(ids(list)) != fmt.Sprint([]int64{root.ID().Int64()}) {
		t.Errorf("List = %v", ids(list))
	}
	// Deleted organizations keep their names for issued tokens and user details.
	names, err := svc.NamesOf(ctx, []int64{team.ID().Int64()})
	if err != nil || names[team.ID().Int64()] != "チーム" {
		t.Errorf("NamesOf = %v, %v", names, err)
	}
}

func TestDuplicateNamesAmongSiblingsOnly(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	root := add(t, svc, "部", nil)
	add(t, svc, "課", root)

	if _, err := svc.Add(ctx, admin, "部", nil); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("duplicate top level: %v", err)
	}
	// The Python version rejected this: it compared a new top-level organization with every organization.
	if _, err := svc.Add(ctx, admin, "課", nil); err != nil {
		t.Errorf("top level named like a child: %v", err)
	}
	missing := int64(999)
	if _, err := svc.Add(ctx, admin, "x", &missing); !errors.Is(err, domain.ErrParentNotFound) {
		t.Errorf("missing parent: %v", err)
	}
	if _, err := svc.Add(ctx, principaltest.User(2, false), "x", nil); !errors.Is(err, app.ErrNotAllowedAdd) {
		t.Errorf("not admin: %v", err)
	}
}

func TestNamesForTokens(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	root := add(t, svc, "部", nil)
	team := add(t, svc, "チーム", root)

	n, err := svc.Names(ctx, team.ID().Int64())
	if err != nil || n == nil || n.Name != "チーム" || n.FullName != "部 チーム" {
		t.Errorf("live: %+v, %v", n, err)
	}
	if err := svc.Remove(ctx, admin, team.ID().Int64()); err != nil {
		t.Fatal(err)
	}
	// As in the Python version, a deleted organization keeps its name but has no full name.
	n, err = svc.Names(ctx, team.ID().Int64())
	if err != nil || n == nil || n.Name != "チーム" || n.FullName != "" {
		t.Errorf("deleted: %+v, %v", n, err)
	}
	if n, err := svc.Names(ctx, 999); err != nil || n != nil {
		t.Errorf("unknown: %+v, %v", n, err)
	}
}

// The unique index catches a duplicate that slipped past the aggregate, e.g. two changes saved without the lock.
func TestDatabaseRejectsDuplicateSiblings(t *testing.T) {
	ctx := context.Background()
	_, db := newServiceAndDB(t)
	repo := infra.NewOrganizations(db)
	name, _ := domain.NewName("部")

	h1, _ := repo.Load(ctx)
	h2, _ := repo.Load(ctx)
	id1, _ := repo.NextID(ctx)
	id2, _ := repo.NextID(ctx)
	if _, err := h1.Add(id1, name, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := h2.Add(id2, name, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, h1); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, h2); !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("second save: %v", err)
	}
}
