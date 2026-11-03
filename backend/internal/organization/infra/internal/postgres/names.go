package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/organization/app"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type Names struct{ db *database.DB }

var _ app.NameReader = (*Names)(nil)

func NewNames(db *database.DB) *Names { return &Names{db: db} }

// As in the Python version, the name is returned even for a deleted organization,
// but the full name is empty.
func (r *Names) Names(ctx context.Context, id int64) (_ *app.Names, err error) {
	defer derrors.Wrap(&err, "organization.Names.Names")
	var n app.Names
	err = r.db.Q(ctx).QueryRow(ctx, `
WITH RECURSIVE chain AS (
    SELECT id, name, parent_id, 0 AS layer FROM organizations WHERE id = $1 AND deleted_at IS NULL
    UNION
    SELECT o.id, o.name, o.parent_id, c.layer - 1 FROM organizations o JOIN chain c ON o.id = c.parent_id
)
SELECT o.name, COALESCE((SELECT string_agg(name, ' ' ORDER BY layer) FROM chain), '')
  FROM organizations o WHERE o.id = $1`, id).Scan(&n.Name, &n.FullName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *Names) NamesOf(ctx context.Context, ids []int64) (_ map[int64]string, err error) {
	defer derrors.Wrap(&err, "organization.Names.NamesOf")
	names := map[int64]string{}
	if len(ids) == 0 {
		return names, nil
	}
	rows, err := r.db.Q(ctx).Query(ctx, `SELECT id, name FROM organizations WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id   int64
			name string
		)
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		names[id] = name
	}
	return names, rows.Err()
}
