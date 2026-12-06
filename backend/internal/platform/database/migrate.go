package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"regexp"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// migrations/NNNN_<name>.sql are applied in order and recorded in schema_migrations.

//go:embed migrations/*.sql
var migrationFiles embed.FS

type Migration struct {
	// Version is the file name without .sql, e.g. 0001_initial.
	Version string
	SQL     string
}

var migrationName = regexp.MustCompile(`^\d{4}_[a-z0-9_]+\.sql$`)

// advisoryLockKey keeps several servers from migrating at the same time.
const advisoryLockKey = 0x617574685f6d6967 // "auth_mig"

func Migrations() ([]Migration, error) {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	migrations := make([]Migration, 0, len(entries))
	numbers := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if !migrationName.MatchString(name) {
			return nil, fmt.Errorf("マイグレーションのファイル名が正しくありません: %s（NNNN_名前.sql）", name)
		}
		if numbers[name[:4]] {
			return nil, fmt.Errorf("マイグレーションの番号が重複しています: %s", name)
		}
		numbers[name[:4]] = true
		body, err := migrationFiles.ReadFile("migrations/" + name)
		if err != nil {
			return nil, err
		}
		migrations = append(migrations, Migration{Version: strings.TrimSuffix(name, ".sql"), SQL: string(body)})
	}
	return migrations, nil
}

// Migrate applies pending migrations in one transaction, so a failure changes nothing.
// It fails if the database has a migration this binary does not know (e.g. after an upgrade).
func Migrate(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	migrations, err := Migrations()
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, m := range migrations {
		known[m.Version] = true
	}

	var applied []string
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(advisoryLockKey)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
    version    text PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
)`); err != nil {
			return err
		}

		done, err := appliedVersions(ctx, tx)
		if err != nil {
			return err
		}
		for v := range done {
			if !known[v] {
				return fmt.Errorf("データベースに、このバージョンが知らないマイグレーション %s が適用されています（より新しいバージョンで更新された可能性があります）", v)
			}
		}

		for _, m := range migrations {
			if done[m.Version] {
				continue
			}
			if _, err := tx.Exec(ctx, m.SQL); err != nil {
				return fmt.Errorf("マイグレーション %s の適用に失敗しました: %w", m.Version, err)
			}
			if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", m.Version); err != nil {
				return err
			}
			applied = append(applied, m.Version)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, v := range applied {
		slog.InfoContext(ctx, "マイグレーションを適用しました: "+v, slog.String("migration", v))
	}
	return applied, nil
}

func appliedVersions(ctx context.Context, tx pgx.Tx) (map[string]bool, error) {
	rows, err := tx.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	versions, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	done := make(map[string]bool, len(versions))
	for _, v := range versions {
		done[v] = true
	}
	return done, nil
}
