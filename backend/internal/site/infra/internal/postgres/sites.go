// Package postgres stores sites in the sites table.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

type PostgresSiteRepository struct{ db *database.DB }

var _ domain.SiteRepository = (*PostgresSiteRepository)(nil)

func NewPostgresSiteRepository(db *database.DB) *PostgresSiteRepository {
	return &PostgresSiteRepository{db: db}
}

func (r *PostgresSiteRepository) NextID(ctx context.Context) (_ domain.ID, err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.NextID")
	var id int64
	err = r.db.Q(ctx).QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('sites', 'id'))").Scan(&id)
	return domain.RestoreID(id), err
}

func (r *PostgresSiteRepository) List(ctx context.Context) (_ []*domain.Site, err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.List")
	return r.query(ctx, `SELECT id, url FROM sites ORDER BY id`)
}

func (r *PostgresSiteRepository) Find(ctx context.Context, id domain.ID) (_ *domain.Site, err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.Find")
	return r.first(r.query(ctx, `SELECT id, url FROM sites WHERE id = $1`, id.Int64()))
}

func (r *PostgresSiteRepository) FindByURL(ctx context.Context, url domain.URL) (_ *domain.Site, err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.FindByURL")
	return r.first(r.query(ctx, `SELECT id, url FROM sites WHERE url = $1 ORDER BY id LIMIT 1`, url.String()))
}

func (r *PostgresSiteRepository) Create(ctx context.Context, s *domain.Site) (err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.Create")
	_, err = r.db.Q(ctx).Exec(ctx, `INSERT INTO sites (id, url) VALUES ($1, $2)`, s.ID().Int64(), s.URL().String())
	return err
}

func (r *PostgresSiteRepository) Delete(ctx context.Context, id domain.ID) (err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.Delete")
	_, err = r.db.Q(ctx).Exec(ctx, `DELETE FROM sites WHERE id = $1`, id.Int64())
	return err
}

func (r *PostgresSiteRepository) first(sites []*domain.Site, err error) (*domain.Site, error) {
	if err != nil || len(sites) == 0 {
		return nil, err
	}
	return sites[0], nil
}

func (r *PostgresSiteRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.Site, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	sites, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.Site, error) {
		var (
			id  int64
			url string
		)
		if err := row.Scan(&id, &url); err != nil {
			return nil, err
		}
		return domain.RestoreSite(domain.RestoreID(id), domain.RestoreURL(url)), nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return sites, err
}
