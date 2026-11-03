package postgres

import (
	"context"
	"errors"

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

func (r *Organizations) List(ctx context.Context) (_ []*domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Organizations.List")
	return r.query(ctx, `SELECT id, name, parent_id FROM organizations WHERE deleted_at IS NULL ORDER BY id`)
}

func (r *Organizations) Find(ctx context.Context, id domain.ID) (_ *domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Organizations.Find")
	orgs, err := r.query(ctx, `SELECT id, name, parent_id FROM organizations WHERE id = $1 AND deleted_at IS NULL`, id.Int64())
	if err != nil || len(orgs) == 0 {
		return nil, err
	}
	return orgs[0], nil
}

// Unlike the Python version, deleted organizations are skipped while walking the tree too.
func (r *Organizations) Ancestors(ctx context.Context, id domain.ID) (_ []*domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Organizations.Ancestors")
	return r.query(ctx, `
WITH RECURSIVE chain AS (
    SELECT id, name, parent_id, 0 AS layer FROM organizations WHERE id = $1 AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, o.name, o.parent_id, c.layer - 1
      FROM organizations o JOIN chain c ON o.id = c.parent_id
     WHERE o.deleted_at IS NULL
)
SELECT id, name, parent_id FROM chain ORDER BY layer`, id.Int64())
}

func (r *Organizations) Descendants(ctx context.Context, id domain.ID) (_ []*domain.Organization, err error) {
	defer derrors.Wrap(&err, "organization.Organizations.Descendants")
	return r.query(ctx, `
WITH RECURSIVE tree AS (
    SELECT id, name, parent_id, 0 AS layer FROM organizations WHERE id = $1 AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, o.name, o.parent_id, t.layer + 1
      FROM organizations o JOIN tree t ON o.parent_id = t.id
     WHERE o.deleted_at IS NULL
)
SELECT id, name, parent_id FROM tree ORDER BY layer, id`, id.Int64())
}

func (r *Organizations) Create(ctx context.Context, o *domain.Organization) (err error) {
	defer derrors.Wrap(&err, "organization.Organizations.Create")
	var parent *int64
	if p := o.Parent(); p != nil {
		v := p.Int64()
		parent = &v
	}
	_, err = r.db.Q(ctx).Exec(ctx, `INSERT INTO organizations (id, name, parent_id) VALUES ($1, $2, $3)`,
		o.ID().Int64(), o.Name().String(), parent)
	return err
}

// Delete keeps the row (Python version: delete_flag) so that names in issued tokens and history stay readable.
func (r *Organizations) Delete(ctx context.Context, id domain.ID) (err error) {
	defer derrors.Wrap(&err, "organization.Organizations.Delete")
	_, err = r.db.Q(ctx).Exec(ctx,
		`UPDATE organizations SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, id.Int64())
	return err
}

func (r *Organizations) query(ctx context.Context, sql string, args ...any) ([]*domain.Organization, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	orgs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.Organization, error) {
		var (
			id     int64
			name   string
			parent *int64
		)
		if err := row.Scan(&id, &name, &parent); err != nil {
			return nil, err
		}
		var p *domain.ID
		if parent != nil {
			v := domain.RestoreID(*parent)
			p = &v
		}
		return domain.RestoreOrganization(domain.RestoreID(id), domain.RestoreName(name), p), nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return orgs, err
}
