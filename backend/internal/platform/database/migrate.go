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
// A migration that the previous release still works with says so in a line
//
//	-- rollback-to: <the previous release's last migration>
//
// and a version that knows that migration may then run on a database that has this one applied
// (ADR-014). Without the line, versions that do not know the migration refuse to start.

//go:embed migrations/*.sql
var migrationFiles embed.FS

type Migration struct {
	// Version is the file name without .sql, e.g. 0001_initial.
	Version string
	SQL     string
	// RollbackTo is the migration a version must know to keep running with this one applied;
	// empty if versions that do not know this migration must not run.
	RollbackTo string
}

var (
	migrationName  = regexp.MustCompile(`^\d{4}_[a-z0-9_]+\.sql$`)
	rollbackToLine = regexp.MustCompile(`(?m)^-- rollback-to:[ \t]*(\S*)[ \t]*\r?$`)
)

// advisoryLockKey keeps several servers from migrating at the same time.
const advisoryLockKey = 0x617574685f6d6967 // "auth_mig"

func Migrations() ([]Migration, error) {
	return readMigrations(migrationFiles, "migrations")
}

func readMigrations(fsys fs.FS, dir string) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	migrations := make([]Migration, 0, len(entries))
	numbers := map[string]bool{}
	earlier := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if !migrationName.MatchString(name) {
			return nil, fmt.Errorf("マイグレーションのファイル名が正しくありません: %s（NNNN_名前.sql）", name)
		}
		if numbers[name[:4]] {
			return nil, fmt.Errorf("マイグレーションの番号が重複しています: %s", name)
		}
		numbers[name[:4]] = true
		body, err := fs.ReadFile(fsys, dir+"/"+name)
		if err != nil {
			return nil, err
		}
		m := Migration{Version: strings.TrimSuffix(name, ".sql"), SQL: string(body)}
		switch lines := rollbackToLine.FindAllStringSubmatch(m.SQL, -1); {
		case len(lines) > 1:
			return nil, fmt.Errorf("%s に rollback-to が複数あります", name)
		case len(lines) == 1:
			m.RollbackTo = lines[0][1]
			if !earlier[m.RollbackTo] {
				return nil, fmt.Errorf("%s の rollback-to（%q）が、これより前のマイグレーションではありません", name, m.RollbackTo)
			}
		}
		earlier[m.Version] = true
		migrations = append(migrations, m)
	}
	return migrations, nil
}

// Migrate applies pending migrations in one transaction, so a failure changes nothing.
// A database with migrations this binary does not know (applied by a newer version) is accepted
// only if each of them names, in rollback-to, a migration this binary knows.
func Migrate(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	migrations, err := Migrations()
	if err != nil {
		return nil, err
	}
	return migrate(ctx, pool, migrations)
}

func migrate(ctx context.Context, pool *pgxpool.Pool, migrations []Migration) ([]string, error) {
	known := map[string]bool{}
	for _, m := range migrations {
		known[m.Version] = true
	}

	var applied, newer []string
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(advisoryLockKey)); err != nil {
			return err
		}
		// rollback_to was added in 1.2.0; rows applied before then have NULL, and every binary
		// since then knows them.
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
    version    text PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE schema_migrations ADD COLUMN IF NOT EXISTS rollback_to text`); err != nil {
			return err
		}

		done, err := appliedVersions(ctx, tx)
		if err != nil {
			return err
		}
		for v, rollbackTo := range done {
			if known[v] {
				continue
			}
			if rollbackTo == "" || !known[rollbackTo] {
				return fmt.Errorf("データベースに、このバージョンが知らないマイグレーション %s が適用されています。"+
					"より新しいバージョンで更新されたデータベースで、このバージョンには戻せません"+
					"（戻せるのは 1 つ前の版までで、戻せない版もあります。更新の前に取ったスナップショットから復元してください）", v)
			}
			newer = append(newer, v)
		}

		for _, m := range migrations {
			if _, ok := done[m.Version]; ok {
				continue
			}
			if _, err := tx.Exec(ctx, m.SQL); err != nil {
				return fmt.Errorf("マイグレーション %s の適用に失敗しました: %w", m.Version, err)
			}
			if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version, rollback_to) VALUES ($1, NULLIF($2, ''))",
				m.Version, m.RollbackTo); err != nil {
				return err
			}
			applied = append(applied, m.Version)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(newer) > 0 {
		sort.Strings(newer)
		slog.WarnContext(ctx, "新しいバージョンのマイグレーションが適用されたデータベースで動きます（切り戻し）: "+strings.Join(newer, ", "),
			slog.Any("newer_migrations", newer))
	}
	for _, v := range applied {
		slog.InfoContext(ctx, "マイグレーションを適用しました: "+v, slog.String("migration", v))
	}
	return applied, nil
}

// appliedVersions maps each applied migration to its rollback_to ("" if none).
func appliedVersions(ctx context.Context, tx pgx.Tx) (map[string]string, error) {
	rows, err := tx.Query(ctx, "SELECT version, coalesce(rollback_to, '') FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	done := map[string]string{}
	var version, rollbackTo string
	_, err = pgx.ForEachRow(rows, []any{&version, &rollbackTo}, func() error {
		done[version] = rollbackTo
		return nil
	})
	return done, err
}
