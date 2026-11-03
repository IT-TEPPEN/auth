package postgres

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/app"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// Names reads organization names, deleted organizations included.
type Names struct{ db *database.DB }

var _ app.NameHistory = (*Names)(nil)

func NewNames(db *database.DB) *Names { return &Names{db: db} }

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
