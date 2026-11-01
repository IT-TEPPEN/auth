// Package postgres は、organization のリポジトリを PostgreSQL で実装する。
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/organization/app"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// Names は app.NameReader の実装（organizations）。
type Names struct{ db *database.DB }

var _ app.NameReader = (*Names)(nil)

// NewNames は Names を作る。
func NewNames(db *database.DB) *Names { return &Names{db: db} }

// Names は app.NameReader の実装。
// 組織名は削除済みでも返し、上位を含む名前は、その組織が削除済みなら空にする（Python 版と同じ）。
func (r *Names) Names(ctx context.Context, id int64) (*app.Names, error) {
	var n app.Names
	err := r.db.Q(ctx).QueryRow(ctx, `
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
