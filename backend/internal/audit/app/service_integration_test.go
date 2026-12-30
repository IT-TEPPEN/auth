//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/audit/app"
	"github.com/IT-TEPPEN/auth/internal/audit/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/jackc/pgx/v5/pgxpool"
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

type users map[int64]app.User

func (u users) Users(_ context.Context, ids []int64) (map[int64]app.User, error) {
	out := map[int64]app.User{}
	for _, id := range ids {
		if v, ok := u[id]; ok {
			out[id] = v
		}
	}
	return out, nil
}

var (
	admin    = principaltest.User(1, true)
	notAdmin = principaltest.User(7, false)
	day      = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
)

// service is the audit use cases under test, called as the tests read best.
type service struct {
	list   *app.ListAuditEventsUsecase
	export *app.ExportAuditEventsUsecase
}

func (s service) List(ctx context.Context, actor principal.Principal, f app.FilterInput) (app.ListAuditEventsOutput, error) {
	return s.list.Run(ctx, app.ListAuditEventsInput{Actor: actor, FilterInput: f})
}

func (s service) Export(ctx context.Context, actor principal.Principal, f app.FilterInput) ([]app.Event, error) {
	output, err := s.export.Run(ctx, app.ExportAuditEventsInput{Actor: actor, FilterInput: f})
	return output.Events, err
}

func setup(t *testing.T) (service, *pgxpool.Pool) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	db := database.NewDB(pool)
	events := infra.NewPostgresAuditEventRepository(db)
	directory := users{1: {Email: "admin@example.com"}, 7: {Email: "taro@example.com", Name: "山田 太郎"}}
	return service{
		list: app.NewListAuditEventsUsecase(app.ListAuditEventsDeps{AuditEventRepository: events, UserDirectoryPort: directory}),
		export: app.NewExportAuditEventsUsecase(app.ExportAuditEventsDeps{
			AuditEventRepository: events, UserDirectoryPort: directory, AuditLogPort: infra.NewPostgresAuditLog(db),
		}),
	}, pool
}

// insert writes events directly, to choose their time; the writer always uses now.
func insert(t *testing.T, pool *pgxpool.Pool, at time.Time, actorType, actorID, action, target, result string) {
	t.Helper()
	var targetType, targetID, actor *string
	if target != "" {
		typ, id, _ := strings.Cut(target, "/")
		targetType, targetID = &typ, &id
	}
	if actorID != "" {
		actor = &actorID
	}
	_, err := pool.Exec(context.Background(), `INSERT INTO audit_events
		(occurred_at, actor_type, actor_id, action, target_type, target_id, result, reason, ip, details)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CASE WHEN $7 = 'success' THEN NULL ELSE 'x' END, '10.0.0.1', '{"k": 1}')`,
		at, actorType, actor, action, targetType, targetID, result)
	if err != nil {
		t.Fatal(err)
	}
}

func summary(events []app.Event) string {
	var out []string
	for _, e := range events {
		out = append(out, fmt.Sprintf("%s %s", e.Action, e.OccurredAt.UTC().Format("01-02")))
	}
	return strings.Join(out, ",")
}

func TestFilters(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)
	insert(t, pool, day, "anonymous", "", "auth:sign_in", "users/7", "failure")
	insert(t, pool, day.AddDate(0, 0, 1), "user", "7", "auth:sign_in", "users/7", "success")
	insert(t, pool, day.AddDate(0, 0, 2), "user", "1", "users:grant_admin", "users/7", "success")
	insert(t, pool, day.AddDate(0, 0, 3), "user", "7", "users:deactivate", "users/1", "denied")
	insert(t, pool, day.AddDate(0, 0, 4), "user", "1", "sites:create", "sites/3", "success")

	at := func(d int) *time.Time { v := day.AddDate(0, 0, d); return &v }
	for _, c := range []struct {
		name string
		f    app.FilterInput
		want string
	}{
		{"all, newest first", app.FilterInput{}, "sites:create 12-05,users:deactivate 12-04,users:grant_admin 12-03,auth:sign_in 12-02,auth:sign_in 12-01"},
		{"from is inclusive, to exclusive", app.FilterInput{From: at(1), To: at(3)}, "users:grant_admin 12-03,auth:sign_in 12-02"},
		{"actor", app.FilterInput{ActorType: "user", ActorID: "7"}, "users:deactivate 12-04,auth:sign_in 12-02"},
		{"one action", app.FilterInput{Action: "auth:sign_in"}, "auth:sign_in 12-02,auth:sign_in 12-01"},
		{"every action of a resource", app.FilterInput{Action: "users:"}, "users:deactivate 12-04,users:grant_admin 12-03"},
		{"a resource is not a prefix of another", app.FilterInput{Action: "user:"}, ""},
		{"target", app.FilterInput{TargetType: "users", TargetID: "7"}, "users:grant_admin 12-03,auth:sign_in 12-02,auth:sign_in 12-01"},
		{"result", app.FilterInput{Result: "denied"}, "users:deactivate 12-04"},
		{"combined", app.FilterInput{Action: "auth:", Result: "success"}, "auth:sign_in 12-02"},
	} {
		page, err := svc.List(ctx, admin, c.f)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := summary(page.Events); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}

	// Users are named; the anonymous actor and the site target are not.
	page, _ := svc.List(ctx, admin, app.FilterInput{})
	e := page.Events[1] // users:deactivate by 7 on 1
	if e.ActorUser == nil || e.ActorUser.Name != "山田 太郎" || e.TargetUser == nil || e.TargetUser.Email != "admin@example.com" {
		t.Errorf("users = %+v, %+v", e.ActorUser, e.TargetUser)
	}
	if page.Events[0].TargetUser != nil || page.Events[4].ActorUser != nil {
		t.Error("only users are named")
	}
	if e.IP != "10.0.0.1" || fmt.Sprint(e.Details) != "map[k:1]" || e.Reason != "x" {
		t.Errorf("entry = %+v", e.Entry)
	}
}

// Everything about an app: what it did and was refused, what went through it, and what was decided on
// it, its system users and its API.
func TestEventsOfAnApp(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)
	for i, e := range []struct{ action, target, result, details string }{
		{"apps:approve", "apps/app-a", "success", `{}`},
		{"apps:approve", "apps/app-b", "success", `{}`},
		{"apis:create", "apis/api-a", "success", `{"app_id": "app-a"}`},
		{"apis:create", "apis/api-b", "success", `{"app_id": "app-b"}`},
		{"system_users:create", "system_users/su-a", "success", `{"app_id": "app-a"}`},
		{"system_users:create", "system_users/su-b", "success", `{"app_id": "app-b"}`},
		{"system_users:deactivate", "system_users/su-a", "success", `{}`},
		{"system_users:deactivate", "system_users/su-b", "success", `{}`},
		{"apis:update", "apis/api-a", "success", `{}`},
		{"apis:update", "apis/api-b", "success", `{}`},
		{"grants:approve", "grants/uses", "success", `{"app_id": "app-a", "api_id": "api-b"}`},
		{"grants:approve", "grants/used", "success", `{"app_id": "app-b", "api_id": "api-a"}`},
		{"grants:approve", "grants/other", "success", `{"app_id": "app-b", "api_id": "api-b"}`},
		{"user_tokens:issue", "users/1", "success", `{"client_id": "app-a"}`},
		{"user_tokens:issue", "users/2", "success", `{"client_id": "app-b"}`},
		{"user_tokens:issue", "users/3", "denied", `{"client_id": "app-b", "actors": ["app-b", "app-a"]}`},
		{"user_tokens:issue", "users/4", "failure", `{"client_id": "app-b", "issued_to": "app-a"}`},
		{"user_tokens:issue", "users/5", "success", `{"client_id": "app-a-2"}`},
		{"sites:create", "sites/1", "success", `{}`},
	} {
		kind, id, _ := strings.Cut(e.target, "/")
		if _, err := pool.Exec(ctx, `INSERT INTO audit_events (occurred_at, actor_type, action, target_type, target_id, result, details)
			VALUES ($1, 'system', $2, $3, $4, $5, $6)`, day.AddDate(0, 0, i), e.action, kind, id, e.result, e.details); err != nil {
			t.Fatal(err)
		}
	}
	page, err := svc.List(ctx, admin, app.FilterInput{AppID: "app-a"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range page.Events {
		got = append(got, e.TargetType+"/"+e.TargetID)
	}
	want := "users/4 users/3 users/1 grants/used grants/uses apis/api-a system_users/su-a system_users/su-a apis/api-a apps/app-a"
	if strings.Join(got, " ") != want {
		t.Errorf("got  %s\nwant %s", strings.Join(got, " "), want)
	}
	page, err = svc.List(ctx, admin, app.FilterInput{AppID: "app-a", Result: "denied"})
	if err != nil || len(page.Events) != 1 || page.Events[0].TargetID != "3" {
		t.Errorf("denied = %+v, %v", page.Events, err)
	}
}

func TestPages(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)
	if _, err := pool.Exec(ctx, `INSERT INTO audit_events (occurred_at, actor_type, action, result)
		SELECT now(), 'system', 'users:lock', 'success' FROM generate_series(1, 250)`); err != nil {
		t.Fatal(err)
	}
	var sizes []int
	f := app.FilterInput{}
	for {
		page, err := svc.List(ctx, admin, f)
		if err != nil {
			t.Fatal(err)
		}
		sizes = append(sizes, len(page.Events))
		if page.NextBeforeID == 0 {
			break
		}
		if page.NextBeforeID != page.Events[len(page.Events)-1].ID {
			t.Fatalf("next = %d", page.NextBeforeID)
		}
		f.BeforeID = page.NextBeforeID
	}
	if fmt.Sprint(sizes) != "[100 100 50]" {
		t.Errorf("pages = %v", sizes)
	}
}

func TestExportIsRecorded(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)
	insert(t, pool, day, "user", "7", "auth:sign_in", "users/7", "success")
	insert(t, pool, day, "user", "1", "sites:create", "sites/3", "success")

	from := day.Add(-time.Hour)
	events, err := svc.Export(ctx, admin, app.FilterInput{From: &from, Action: "auth:"})
	if err != nil || summary(events) != "auth:sign_in 12-01" {
		t.Fatalf("Export = %s, %v", summary(events), err)
	}
	var recorded string
	if err := pool.QueryRow(ctx, `SELECT actor_type || '/' || actor_id || ' ' || action || ' ' || result || ' ' || details::text
		FROM audit_events ORDER BY id DESC LIMIT 1`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if want := `user/1 audit_events:export success {"from": "2026-11-30T23:00:00Z", "count": 1, "action": "auth:"}`; recorded != want {
		t.Errorf("recorded = %s\nwant %s", recorded, want)
	}
}

func TestExportIsLimited(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)
	if _, err := pool.Exec(ctx, `INSERT INTO audit_events (occurred_at, actor_type, action, result)
		SELECT now(), 'system', 'users:lock', 'success' FROM generate_series(1, $1)`, app.ExportLimit+1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Export(ctx, admin, app.FilterInput{}); !errors.Is(err, app.ErrTooManyToExport) {
		t.Errorf("err = %v", err)
	}
	if events, err := svc.Export(ctx, admin, app.FilterInput{BeforeID: app.ExportLimit + 1}); err != nil || len(events) != app.ExportLimit {
		t.Errorf("at the limit: %d, %v", len(events), err)
	}
}

func TestOnlyAdminsRead(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	_, err := svc.List(ctx, notAdmin, app.FilterInput{})
	if d := new(audit.Denial); !errors.As(err, &d) || !errors.Is(err, app.ErrNotAllowedList) || d.Action != "audit_events:list" {
		t.Errorf("List: %v", err)
	}
	_, err = svc.Export(ctx, notAdmin, app.FilterInput{})
	if d := new(audit.Denial); !errors.As(err, &d) || !errors.Is(err, app.ErrNotAllowedExport) || d.Action != "audit_events:export" {
		t.Errorf("Export: %v", err)
	}
	t1, t2 := day, day
	if _, err := svc.List(ctx, admin, app.FilterInput{From: &t1, To: &t2}); !errors.Is(err, app.ErrInvalidPeriod) {
		t.Errorf("List, empty period: %v", err)
	}
	if _, err := svc.Export(ctx, admin, app.FilterInput{From: &t1, To: &t2}); !errors.Is(err, app.ErrInvalidPeriod) {
		t.Errorf("Export, empty period: %v", err)
	}
}

// The events are handed out only once their export is recorded.
func TestExportFailsWithoutItsRecord(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)
	if _, err := pool.Exec(ctx, `CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'refused'; END $$;
		CREATE TRIGGER refuse BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION refuse()`); err != nil {
		t.Fatal(err)
	}
	if events, err := svc.Export(ctx, admin, app.FilterInput{}); err == nil || events != nil {
		t.Errorf("events = %v, err = %v", events, err)
	}
}
