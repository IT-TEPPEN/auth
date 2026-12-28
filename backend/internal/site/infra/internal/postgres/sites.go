// Package postgres stores sites in the sites table.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/site/app"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

type PostgresSiteRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

type AuditLogWriter interface {
	Record(ctx context.Context, event audit.Event) error
}

var _ domain.SiteRepository = (*PostgresSiteRepository)(nil)

func NewPostgresSiteRepository(db *database.DB, auditLog AuditLogWriter) *PostgresSiteRepository {
	return &PostgresSiteRepository{db: db, auditLog: auditLog}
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

func (r *PostgresSiteRepository) FindByURL(ctx context.Context, url domain.URL) (_ *domain.Site, err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.FindByURL")
	return r.first(r.query(ctx, `SELECT id, url FROM sites WHERE url = $1 ORDER BY id LIMIT 1`, url.String()))
}

func (r *PostgresSiteRepository) Create(ctx context.Context, site *domain.Site) (err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := r.db.Q(ctx).Exec(ctx, `INSERT INTO sites (id, url) VALUES ($1, $2)`, site.ID().Int64(), site.URL().String()); err != nil {
			return err
		}
		return r.recordEvents(ctx, site)
	})
}

func (r *PostgresSiteRepository) Delete(ctx context.Context, id domain.ID, change func(context.Context, *domain.Site) error) (err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.Delete")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		site, err := r.first(r.query(ctx, `SELECT id, url FROM sites WHERE id = $1 FOR UPDATE`, id.Int64()))
		if err != nil {
			return err
		}
		if site == nil {
			return domain.ErrNotFound
		}
		if err := change(ctx, site); err != nil {
			return err
		}
		if _, err := r.db.Q(ctx).Exec(ctx, `DELETE FROM sites WHERE id = $1`, id.Int64()); err != nil {
			return err
		}
		return r.recordEvents(ctx, site)
	})
}

func (r *PostgresSiteRepository) recordEvents(ctx context.Context, site *domain.Site) error {
	for _, event := range site.Events() {
		auditEvent, err := app.AuditEventOf(event)
		if err != nil {
			return err
		}
		if err := r.auditLog.Record(ctx, auditEvent); err != nil {
			return err
		}
	}
	return nil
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
