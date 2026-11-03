package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type Organizations struct{ db *database.DB }

var _ domain.Repository = (*Organizations)(nil)

func NewOrganizations(db *database.DB) *Organizations { return &Organizations{db: db} }

func (r *Organizations) NextID(ctx context.Context) (_ domain.ID, err error) {
	defer derrors.Wrap(&err, "organization.Organizations.NextID")
	var id int64
	err = r.db.Q(ctx).QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('organizations', 'id'))").Scan(&id)
	return domain.RestoreID(id), err
}

func (r *Organizations) Load(ctx context.Context) (_ *domain.Hierarchy, err error) {
	defer derrors.Wrap(&err, "organization.Organizations.Load")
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

// Deleted organizations keep their row (Python version: delete_flag), so their names stay readable.
func (r *Organizations) Save(ctx context.Context, h *domain.Hierarchy) (err error) {
	defer derrors.Wrap(&err, "organization.Organizations.Save")
	added, removed := h.PendingChanges()
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		for _, id := range removed {
			if _, err := r.db.Q(ctx).Exec(ctx,
				`UPDATE organizations SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
				id.Int64()); err != nil {
				return err
			}
		}
		for _, o := range added {
			var parent *int64
			if p := o.ParentID(); p != nil {
				v := p.Int64()
				parent = &v
			}
			if _, err := r.db.Q(ctx).Exec(ctx, `INSERT INTO organizations (id, name, parent_id) VALUES ($1, $2, $3)`,
				o.ID().Int64(), o.Name().String(), parent); err != nil {
				if constraint, ok := database.UniqueViolation(err); ok && constraint == "organizations_sibling_name_key" {
					return domain.ErrDuplicateName
				}
				return err
			}
		}
		return nil
	})
}
