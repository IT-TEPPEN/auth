// Package postgres writes the audit log to audit_events, copies each event to the application log,
// and reads the events back for the admin screen.
package postgres

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

// PostgresAuditLog joins the caller's transaction, so that an operation and its record are committed together
// or not at all (ADR-012). Record failures and denials outside the operation's transaction, since
// that one rolls back.
type PostgresAuditLog struct {
	db  *database.DB
	now func() time.Time
}

func NewPostgresAuditLog(db *database.DB) *PostgresAuditLog {
	return &PostgresAuditLog{db: db, now: time.Now}
}

func (w *PostgresAuditLog) Record(ctx context.Context, e audit.Event) (err error) {
	defer derrors.Wrap(&err, "audit.PostgresAuditLog.Record")
	if err := e.Validate(); err != nil {
		return err
	}
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return err
	}
	req, _ := logging.RequestOf(ctx)
	var targetType, targetID *string
	if e.Target != nil {
		targetType, targetID = &e.Target.Type, &e.Target.ID
	}
	occurredAt := w.now()
	_, err = w.db.Q(ctx).Exec(ctx, `
		INSERT INTO audit_events (occurred_at, actor_type, actor_id, action, target_type, target_id,
			result, reason, ip, user_agent, request_id, trace_id, details)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		occurredAt, string(e.Actor.Type), nullable(e.Actor.ID), e.Action, targetType, targetID,
		string(e.Result), nullable(e.Reason), nullable(req.IP), nullable(req.UserAgent),
		nullable(req.ID), nullable(req.TraceID), detailsJSON)
	if err != nil {
		return err
	}
	// The copy goes to CloudWatch Logs, out of reach of anyone who can change the database. Written
	// after the commit, so that it never shows an event that was rolled back.
	w.db.AfterCommit(ctx, func() { logEvent(ctx, occurredAt, e, details) })
	return nil
}

// logEvent nests the event under "audit", since the line also carries the request's own actor.
func logEvent(ctx context.Context, at time.Time, e audit.Event, details map[string]any) {
	attrs := []any{
		slog.Time("occurred_at", at),
		slog.String("actor_type", string(e.Actor.Type)),
	}
	if e.Actor.ID != "" {
		attrs = append(attrs, slog.String("actor_id", e.Actor.ID))
	}
	attrs = append(attrs, slog.String("action", e.Action), slog.String("result", string(e.Result)))
	if e.Target != nil {
		attrs = append(attrs, slog.String("target_type", e.Target.Type), slog.String("target_id", e.Target.ID))
	}
	if e.Reason != "" {
		attrs = append(attrs, slog.String("reason", e.Reason))
	}
	attrs = append(attrs, slog.Any("details", details))
	slog.InfoContext(ctx, "audit", slog.String("log_type", "audit"), slog.Group("audit", attrs...))
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
