package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/audit/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type PostgresAuditEventRepository struct{ db *database.DB }

func NewPostgresAuditEventRepository(db *database.DB) *PostgresAuditEventRepository {
	return &PostgresAuditEventRepository{db: db}
}

// involvesApp: the record of a system user or an API names its app only where it was created, and that
// of a grant names the API.
const involvesApp = `(details->>'client_id' = $%[1]d OR details->>'app_id' = $%[1]d OR details->>'issued_to' = $%[1]d
	OR details->'actors' ? $%[1]d
	OR (target_type = 'apps' AND target_id = $%[1]d)
	OR (target_type, target_id) IN (SELECT target_type, target_id FROM audit_events
		WHERE action IN ('system_users:create', 'apis:create') AND result = 'success' AND details->>'app_id' = $%[1]d)
	OR details->>'api_id' IN (SELECT target_id FROM audit_events
		WHERE action = 'apis:create' AND result = 'success' AND details->>'app_id' = $%[1]d))`

func (r *PostgresAuditEventRepository) Find(ctx context.Context, f domain.Filter, limit int) (_ []*domain.Entry, err error) {
	defer derrors.Wrap(&err, "audit.PostgresAuditEventRepository.Find")
	var where []string
	var args []any
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.From != nil {
		add("occurred_at >= $%d", *f.From)
	}
	if f.To != nil {
		add("occurred_at < $%d", *f.To)
	}
	if f.ActorType != nil {
		add("actor_type = $%d", f.ActorType.String())
	}
	if f.ActorID != "" {
		add("actor_id = $%d", f.ActorID)
	}
	if f.ActionPrefix() {
		// starts_with, not LIKE: an action never has % or _ as a wildcard.
		add("starts_with(action, $%d)", f.Action)
	} else if f.Action != "" {
		add("action = $%d", f.Action)
	}
	if f.TargetType != "" {
		add("target_type = $%d", f.TargetType)
	}
	if f.TargetID != "" {
		add("target_id = $%d", f.TargetID)
	}
	if f.Result != nil {
		add("result = $%d", f.Result.String())
	}
	if f.App != "" {
		add(involvesApp, f.App)
	}
	if f.BeforeID > 0 {
		add("id < $%d", f.BeforeID)
	}
	sql := `SELECT id, occurred_at, actor_type, coalesce(actor_id, ''), action, coalesce(target_type, ''),
		coalesce(target_id, ''), result, coalesce(reason, ''), coalesce(ip, ''), coalesce(user_agent, ''),
		coalesce(request_id, ''), coalesce(trace_id, ''), details FROM audit_events`
	if len(where) > 0 {
		sql += " WHERE " + strings.Join(where, " AND ")
	}
	args = append(args, limit)
	sql += fmt.Sprintf(" ORDER BY id DESC LIMIT $%d", len(args))

	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Entry
	for rows.Next() {
		var e domain.Entry
		var details []byte
		if err := rows.Scan(&e.ID, &e.OccurredAt, &e.ActorType, &e.ActorID, &e.Action, &e.TargetType, &e.TargetID,
			&e.Result, &e.Reason, &e.IP, &e.UserAgent, &e.RequestID, &e.TraceID, &details); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(details, &e.Details); err != nil {
			return nil, err
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}
