//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/organization/app"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/organization/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/audit/audittest"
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

var admin = principaltest.User(1, true)

type usecases struct {
	list     *app.ListOrganizationsUsecase
	parents  *app.ListParentOrganizationsUsecase
	children *app.ListChildOrganizationsUsecase
	add      *app.AddOrganizationUsecase
	remove   *app.RemoveOrganizationUsecase
	names    *app.GetOrganizationNamesInternalUsecase
	namesOf  *app.ListOrganizationNamesInternalUsecase
}

func (u usecases) List(ctx context.Context) ([]*domain.Organization, error) {
	output, err := u.list.Run(ctx)
	return output.Organizations, err
}

func (u usecases) Parents(ctx context.Context, id int64) ([]*domain.Organization, error) {
	output, err := u.parents.Run(ctx, app.ListParentOrganizationsInput{OrganizationID: id})
	return output.Organizations, err
}

func (u usecases) Children(ctx context.Context, id int64) ([]*domain.Organization, error) {
	output, err := u.children.Run(ctx, app.ListChildOrganizationsInput{OrganizationID: id})
	return output.Organizations, err
}

func (u usecases) Add(ctx context.Context, actor principal.Principal, name string, parent *int64) (*domain.Organization, error) {
	output, err := u.add.Run(ctx, app.AddOrganizationInput{Actor: actor, Name: name, ParentID: parent})
	return output.Organization, err
}

func (u usecases) Remove(ctx context.Context, actor principal.Principal, id int64) error {
	return u.remove.Run(ctx, app.RemoveOrganizationInput{Actor: actor, OrganizationID: id})
}

func (u usecases) Names(ctx context.Context, id int64) (*app.Names, error) {
	output, err := u.names.Run(ctx, app.GetOrganizationNamesInternalInput{OrganizationID: id})
	return output.Names, err
}

func (u usecases) NamesOf(ctx context.Context, ids []int64) (map[int64]string, error) {
	output, err := u.namesOf.Run(ctx, app.ListOrganizationNamesInternalInput{OrganizationIDs: ids})
	return output.NamesByID, err
}

func newService(t *testing.T) usecases {
	t.Helper()
	svc, _, _ := newServiceAndDB(t)
	return svc
}

func newServiceAndDB(t *testing.T) (usecases, *audittest.Log, *database.DB) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	db := database.NewDB(pool)
	log := &audittest.Log{}
	repository := infra.NewPostgresOrganizationRepository(db, log)
	nameHistory := infra.NewPostgresNameHistory(db)
	return usecases{
		list:     app.NewListOrganizationsUsecase(app.ListOrganizationsDeps{OrganizationRepository: repository}),
		parents:  app.NewListParentOrganizationsUsecase(app.ListParentOrganizationsDeps{OrganizationRepository: repository}),
		children: app.NewListChildOrganizationsUsecase(app.ListChildOrganizationsDeps{OrganizationRepository: repository}),
		add:      app.NewAddOrganizationUsecase(app.AddOrganizationDeps{OrganizationRepository: repository}),
		remove:   app.NewRemoveOrganizationUsecase(app.RemoveOrganizationDeps{OrganizationRepository: repository}),
		names: app.NewGetOrganizationNamesInternalUsecase(app.GetOrganizationNamesInternalDeps{
			OrganizationRepository: repository, NameHistoryPort: nameHistory,
		}),
		namesOf: app.NewListOrganizationNamesInternalUsecase(app.ListOrganizationNamesInternalDeps{NameHistoryPort: nameHistory}),
	}, log, db
}

func TestChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	svc, log, _ := newServiceAndDB(t)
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

func add(t *testing.T, svc usecases, name string, parent *domain.Organization) *domain.Organization {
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
	// Deleted children do not block the removal of their parent.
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
	// A top-level organization is compared with the other top-level organizations only.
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
	// A deleted organization keeps its name but has no full name.
	n, err = svc.Names(ctx, team.ID().Int64())
	if err != nil || n == nil || n.Name != "チーム" || n.FullName != "" {
		t.Errorf("deleted: %+v, %v", n, err)
	}
	if n, err := svc.Names(ctx, 999); err != nil || n != nil {
		t.Errorf("unknown: %+v, %v", n, err)
	}
}

// The unique index catches a duplicate that slipped past the aggregate, e.g. a row written without the lock.
func TestDatabaseRejectsDuplicateSiblings(t *testing.T) {
	ctx := context.Background()
	_, log, db := newServiceAndDB(t)
	repository := infra.NewPostgresOrganizationRepository(db, log)
	name, _ := domain.NewName("部")
	by, _ := domain.NewAccountID(1)
	id, _ := repository.NextID(ctx)
	other, _ := repository.NextID(ctx)

	err := repository.Update(ctx, func(ctx context.Context, hierarchy *domain.Hierarchy) error {
		if _, err := hierarchy.Add(id, name, nil, by); err != nil {
			return err
		}
		_, err := db.Q(ctx).Exec(ctx, `INSERT INTO organizations (id, name) VALUES ($1, '部')`, other.Int64())
		return err
	})
	if !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("err = %v", err)
	}
	if log.Summary() != "" {
		t.Errorf("audit log: %s", log.Summary())
	}
}

// Adding a child and removing its parent at the same time: one of them must fail, or the child
// would be left under a deleted parent.
func TestConcurrentAddAndRemoveOfParent(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)
	for i := range 20 {
		parent := add(t, svc, fmt.Sprint("部", i), nil)
		parentID := parent.ID().Int64()
		var addErr, removeErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); _, addErr = svc.Add(ctx, admin, "課", &parentID) }()
		go func() { defer wg.Done(); removeErr = svc.Remove(ctx, admin, parentID) }()
		wg.Wait()
		if addErr == nil && removeErr == nil {
			t.Fatalf("round %d: both succeeded", i)
		}
		if !errors.Is(addErr, domain.ErrParentNotFound) && !errors.Is(removeErr, domain.ErrHasChildren) {
			t.Fatalf("round %d: add = %v, remove = %v", i, addErr, removeErr)
		}
	}
}
