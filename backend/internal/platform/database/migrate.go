package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"regexp"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// migrations/NNNN_<名前>.sql を番号順に適用する。
// 適用済みのものは schema_migrations テーブルに記録し、二度は適用しない。

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migration は 1 つのマイグレーション。
type Migration struct {
	// Version はファイル名から .sql を除いたもの（例: 0001_initial）。
	Version string
	SQL     string
}

var migrationName = regexp.MustCompile(`^\d{4}_[a-z0-9_]+\.sql$`)

// advisoryLockKey は、複数のサーバーが同時にマイグレーションしないためのロックの番号。
const advisoryLockKey = 0x617574685f6d6967 // "auth_mig"

// Migrations は、埋め込んだマイグレーションを適用順に返す。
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

// Migrate は、未適用のマイグレーションを適用し、適用したものを返す。
//
// 全体を 1 つのトランザクションで実行するので、途中で失敗した場合は何も変更しない。
// データベースに、このプログラムが知らないマイグレーションが適用されている場合は
// （より新しいバージョンで更新された後など）、エラーにする。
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
		log.Printf("マイグレーションを適用しました: %s", v)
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
