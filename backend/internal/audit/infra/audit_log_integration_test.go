//go:build integration

package infra_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/audit/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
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

func setup(t *testing.T) (*database.DB, *infra.PostgresAuditLog, *bytes.Buffer) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	saved := slog.Default()
	slog.SetDefault(logging.New(&logs, logging.JSON))
	t.Cleanup(func() { slog.SetDefault(saved) })
	db := database.NewDB(pool)
	return db, infra.NewPostgresAuditLog(db), &logs
}

var signIn = audit.Event{
	Actor:   audit.UserActor(7),
	Action:  "auth:sign_in",
	Target:  &audit.Target{Type: "users", ID: "7"},
	Result:  audit.Success,
	Details: map[string]any{"email": "taro@example.com"},
}

func TestRecord(t *testing.T) {
	db, w, logs := setup(t)
	ctx := logging.StartRequest(context.Background(), logging.Request{
		ID: "req-1", TraceID: "trace-1", IP: "192.0.2.1", UserAgent: "agent",
	})
	if err := w.Record(ctx, signIn); err != nil {
		t.Fatal(err)
	}

	var actorType, actorID, action, targetType, targetID, result, ip, ua, requestID, traceID string
	var reason *string
	var details map[string]any
	err := db.Q(ctx).QueryRow(ctx, `SELECT actor_type, actor_id, action, target_type, target_id, result, reason,
		ip, user_agent, request_id, trace_id, details FROM audit_events`).
		Scan(&actorType, &actorID, &action, &targetType, &targetID, &result, &reason, &ip, &ua, &requestID, &traceID, &details)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{actorType, actorID, action, targetType, targetID, result, ip, ua, requestID, traceID}
	want := []string{"user", "7", "auth:sign_in", "users", "7", "success", "192.0.2.1", "agent", "req-1", "trace-1"}
	if strings.Join(got, ",") != strings.Join(want, ",") || reason != nil || details["email"] != "taro@example.com" {
		t.Errorf("row = %v, reason %v, details %v", got, reason, details)
	}

	var line map[string]any
	if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
		t.Fatalf("log: %v: %s", err, logs)
	}
	a, _ := line["audit"].(map[string]any)
	if line["log_type"] != "audit" || line["request_id"] != "req-1" || a["action"] != "auth:sign_in" ||
		a["actor_id"] != "7" || a["target_id"] != "7" {
		t.Errorf("log line = %v", line)
	}
}

func TestRecordRejectsInvalidEvents(t *testing.T) {
	_, w, _ := setup(t)
	e := signIn
	e.Action = "user.sign_in"
	if err := w.Record(context.Background(), e); err == nil {
		t.Error("no error")
	}
}

func TestRecordGoesWithTheTransaction(t *testing.T) {
	db, w, logs := setup(t)
	ctx := context.Background()
	failed := errors.New("the operation failed")
	err := db.WithinTx(ctx, func(ctx context.Context) error {
		if err := w.Record(ctx, signIn); err != nil {
			return err
		}
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if n := count(t, db); n != 0 {
		t.Errorf("rows after a rollback = %d", n)
	}
	if logs.Len() != 0 {
		t.Errorf("logged a rolled-back event: %s", logs)
	}

	err = db.WithinTx(ctx, func(ctx context.Context) error {
		if err := w.Record(ctx, signIn); err != nil {
			return err
		}
		if logs.Len() != 0 {
			t.Error("logged before the commit")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := count(t, db); n != 1 || !strings.Contains(logs.String(), `"log_type":"audit"`) {
		t.Errorf("rows = %d, log = %s", n, logs)
	}
}

func TestEventsAreOnlyAppended(t *testing.T) {
	db, w, _ := setup(t)
	ctx := context.Background()
	if err := w.Record(ctx, signIn); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		"UPDATE audit_events SET result = 'failure'",
		"DELETE FROM audit_events",
		"TRUNCATE audit_events",
	} {
		if _, err := db.Q(ctx).Exec(ctx, sql); err == nil || !strings.Contains(err.Error(), "追記だけ") {
			t.Errorf("%s: err = %v", sql, err)
		}
	}
	if n := count(t, db); n != 1 {
		t.Errorf("rows = %d", n)
	}
}

func count(t *testing.T, db *database.DB) int {
	t.Helper()
	var n int
	if err := db.Q(context.Background()).QueryRow(context.Background(), "SELECT count(*) FROM audit_events").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
