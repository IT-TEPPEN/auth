// Package postgres stores the organization hierarchy in the organizations table.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/organization/app"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type PostgresOrganizationRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

type AuditLogWriter interface {
	Record(ctx context.Context, event audit.Event) error
}

var _ domain.OrganizationRepository = (*PostgresOrganizationRepository)(nil)

func NewPostgresOrganizationRepository(db *database.DB, auditLog AuditLogWriter) *PostgresOrganizationRepository {
	return &PostgresOrganizationRepository{db: db, auditLog: auditLog}
}

// hierarchyLock serializes changes to the hierarchy.
const hierarchyLock = "organization.hierarchy"

func (r *PostgresOrganizationRepository) NextID(ctx context.Context) (_ domain.ID, err error) {
	defer derrors.Wrap(&err, "organization.PostgresOrganizationRepository.NextID")
	var id int64
	err = r.db.Q(ctx).QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('organizations', 'id'))").Scan(&id)
	return domain.RestoreID(id), err
}

func (r *PostgresOrganizationRepository) Load(ctx context.Context) (_ *domain.Hierarchy, err error) {
	defer derrors.Wrap(&err, "organization.PostgresOrganizationRepository.Load")
	rows, err := r.db.Q(ctx).Query(ctx, `SELECT id, name, parent_id FROM organizations WHERE deleted_at IS NULL`)
	if err != nil {
		return nil, err
	}
	saved, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Snapshot, error) {
		var s domain.Snapshot
		err := row.Scan(&s.ID, &s.Name, &s.ParentID)
		return s, err
	})
	if err != nil {
		return nil, err
	}
	return domain.RestoreHierarchy(saved), nil
}

func (r *PostgresOrganizationRepository) Update(ctx context.Context, change func(context.Context, *domain.Hierarchy) error) (err error) {
	defer derrors.Wrap(&err, "organization.PostgresOrganizationRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if err := r.db.Lock(ctx, hierarchyLock); err != nil {
			return err
		}
		hierarchy, err := r.Load(ctx)
		if err != nil {
			return err
		}
		if err := change(ctx, hierarchy); err != nil {
			return err
		}
		for _, event := range hierarchy.Events() {
			if err := r.write(ctx, event); err != nil {
				return err
			}
			auditEvent, err := app.AuditEventOf(event)
			if err != nil {
				return err
			}
			if err := r.auditLog.Record(ctx, auditEvent); err != nil {
				return err
			}
		}
		return nil
	})
}

// A removed organization keeps its row, so its name stays readable.
func (r *PostgresOrganizationRepository) write(ctx context.Context, event domain.Event) error {
	switch e := event.(type) {
	case domain.OrganizationAdded:
		var parent *int64
		if e.Parent != nil {
			v := e.Parent.Int64()
			parent = &v
		}
		_, err := r.db.Q(ctx).Exec(ctx, `INSERT INTO organizations (id, name, parent_id) VALUES ($1, $2, $3)`,
			e.Organization.Int64(), e.Name.String(), parent)
		if constraint, ok := database.UniqueViolation(err); ok && constraint == "organizations_sibling_name_key" {
			return domain.ErrDuplicateName
		}
		return err
	case domain.OrganizationRemoved:
		_, err := r.db.Q(ctx).Exec(ctx,
			`UPDATE organizations SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
			e.Organization.Int64())
		return err
	}
	return fmt.Errorf("unknown event %T", event)
}
