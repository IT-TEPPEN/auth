package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"regexp"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Python 版（Alembic）と同じデータベースを、スキーマを変えずに使い続けるためのマイグレーション。
//
// Alembic は、適用済みのリビジョンを alembic_version テーブルに 1 行で記録している。
// ここでも同じテーブルを読み書きし、Alembic が出力するのと同じ SQL を適用する。
// そのため、Python 版で作ったデータベースに Go 版をそのまま接続でき、
// Go 版で作ったデータベースに Python 版を戻すこともできる。
//
// migrations/NNNN_<リビジョン>.sql を番号順に並べたものが、Alembic のリビジョンの並びになる。

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migration は 1 つのリビジョン。
type Migration struct {
	// Revision は Alembic のリビジョン ID（alembic_version に記録される値）。
	Revision string
	// SQL は適用する SQL。
	SQL string
}

var migrationName = regexp.MustCompile(`^\d{4}_([0-9a-f]{12})\.sql$`)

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
	seen := map[string]bool{}
	for _, e := range entries {
		m := migrationName.FindStringSubmatch(e.Name())
		if m == nil {
			return nil, fmt.Errorf("マイグレーションのファイル名が正しくありません: %s（NNNN_<12桁のリビジョン>.sql）", e.Name())
		}
		if seen[m[1]] {
			return nil, fmt.Errorf("リビジョンが重複しています: %s", m[1])
		}
		seen[m[1]] = true
		body, err := migrationFiles.ReadFile("migrations/" + e.Name())
		if err != nil {
			return nil, err
		}
		migrations = append(migrations, Migration{Revision: m[1], SQL: string(body)})
	}
	return migrations, nil
}

// Head は最新のリビジョン。
func Head() (string, error) {
	ms, err := Migrations()
	if err != nil {
		return "", err
	}
	if len(ms) == 0 {
		return "", nil
	}
	return ms[len(ms)-1].Revision, nil
}

// Migrate は、データベースを最新のリビジョンまで更新し、適用したリビジョンを返す。
//
// 全体を 1 つのトランザクションで実行する（Alembic の PostgreSQL での既定と同じ）。
// 途中で失敗した場合は何も変更しない。
// データベースが、このプログラムの知らないリビジョンになっている場合はエラーにする
// （Python 版で新しいマイグレーションを適用した後などに、誤ってスキーマを壊さないため）。
func Migrate(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	migrations, err := Migrations()
	if err != nil {
		return nil, err
	}

	var applied []string
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(advisoryLockKey)); err != nil {
			return err
		}
		// Alembic が作るものと同じ定義
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS alembic_version (
    version_num VARCHAR(32) NOT NULL,
    CONSTRAINT alembic_version_pkc PRIMARY KEY (version_num)
)`); err != nil {
			return err
		}

		current, err := currentRevision(ctx, tx)
		if err != nil {
			return err
		}
		start := 0
		if current != "" {
			start = -1
			for i, m := range migrations {
				if m.Revision == current {
					start = i + 1
					break
				}
			}
			if start < 0 {
				return fmt.Errorf("データベースのリビジョン %s は、このバージョンでは扱えません（より新しいバージョンで更新された可能性があります）", current)
			}
		}

		for _, m := range migrations[start:] {
			if _, err := tx.Exec(ctx, m.SQL); err != nil {
				return fmt.Errorf("リビジョン %s の適用に失敗しました: %w", m.Revision, err)
			}
			if current == "" {
				_, err = tx.Exec(ctx, "INSERT INTO alembic_version (version_num) VALUES ($1)", m.Revision)
			} else {
				_, err = tx.Exec(ctx, "UPDATE alembic_version SET version_num = $1 WHERE version_num = $2", m.Revision, current)
			}
			if err != nil {
				return err
			}
			current = m.Revision
			applied = append(applied, m.Revision)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, r := range applied {
		log.Printf("マイグレーションを適用しました: %s", r)
	}
	return applied, nil
}

// CurrentRevision は、データベースに記録されているリビジョンを返す。未適用なら空文字。
func CurrentRevision(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	var exists bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('alembic_version') IS NOT NULL").Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		return "", nil
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	return currentRevision(ctx, tx)
}

func currentRevision(ctx context.Context, tx pgx.Tx) (string, error) {
	rows, err := tx.Query(ctx, "SELECT version_num FROM alembic_version")
	if err != nil {
		return "", err
	}
	versions, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", err
	}
	switch len(versions) {
	case 0:
		return "", nil
	case 1:
		return versions[0], nil
	default:
		return "", fmt.Errorf("alembic_version に複数のリビジョンがあります（ブランチには対応していません）: %v", versions)
	}
}
