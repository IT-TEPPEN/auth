//go:build integration

// Python 版（Alembic）とスキーマが一致することを、実際の PostgreSQL と Python 版のイメージで確かめる。
//
//	go test -tags integration ./internal/infrastructure/database/
//
// Docker が必要。Python 版のイメージは LEGACY_IMAGE で変えられる（既定: iteppen/auth-back:0.0.16）。
package database

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	pgUser     = "user"
	pgPassword = "password"
)

var (
	legacyImage = getenvDefault("LEGACY_IMAGE", "iteppen/auth-back:0.0.16")
	pgImage     = getenvDefault("POSTGRES_IMAGE", "postgres:16")

	pg       *postgres.PostgresContainer
	pgNet    *testcontainers.DockerNetwork
	dbSerial atomic.Int64
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	pgNet, err = network.New(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pg, err = postgres.Run(ctx, pgImage,
		postgres.WithUsername(pgUser),
		postgres.WithPassword(pgPassword),
		postgres.WithDatabase("postgres"),
		postgres.BasicWaitStrategies(),
		network.WithNetwork([]string{"db"}, pgNet),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	_ = pg.Terminate(ctx)
	_ = pgNet.Remove(ctx)
	os.Exit(code)
}

// Python 版が作ったスキーマと、Go 版が作ったスキーマが一致する。
func TestSchemaMatchesPython(t *testing.T) {
	ctx := context.Background()
	pyDB := newDatabase(t)
	alembic(t, pyDB, "upgrade", "head")

	goDB := newDatabase(t)
	applied := migrate(t, goDB)

	if len(applied) != len(alembicRevisions) {
		t.Errorf("適用したリビジョン: %v", applied)
	}
	assertSameSchema(t, dumpSchema(t, pyDB), dumpSchema(t, goDB))
	assertRevision(t, ctx, goDB, "66903eddbbb9")
}

// Python 版がどのリビジョンまで適用していても、Go 版が続きから適用して同じスキーマになる。
func TestMigrateContinuesFromPythonRevision(t *testing.T) {
	want := dumpSchema(t, pythonHeadDatabase(t))

	for i, rev := range alembicRevisions {
		t.Run(rev, func(t *testing.T) {
			db := newDatabase(t)
			alembic(t, db, "upgrade", rev)

			applied := migrate(t, db)

			if fmt.Sprint(applied) != fmt.Sprint(alembicRevisions[i+1:]) {
				t.Errorf("適用したリビジョン: got %v, want %v", applied, alembicRevisions[i+1:])
			}
			assertSameSchema(t, want, dumpSchema(t, db))
		})
	}
}

// 既存のデータは残る（jwks から jwk への移し替えを含む）。
func TestMigrateKeepsExistingData(t *testing.T) {
	ctx := context.Background()
	db := newDatabase(t)
	alembic(t, db, "upgrade", "678faaef0f9c")
	pool := connect(t, db)
	if _, err := pool.Exec(ctx, `
INSERT INTO authentications (email, password, validated, created_at, updated_at, delete_flag)
VALUES ('a@example.com', 'x', true, now(), now(), false);
INSERT INTO jwks (n, e, kid, kty, alg) VALUES ('n', 'AQAB', 'k1', 'RSA', 'RS256');`); err != nil {
		t.Fatal(err)
	}

	migrate(t, db)

	var email, kid string
	if err := pool.QueryRow(ctx, "SELECT email FROM authentications").Scan(&email); err != nil || email != "a@example.com" {
		t.Errorf("authentications: %q, %v", email, err)
	}
	if err := pool.QueryRow(ctx, "SELECT kid FROM jwk").Scan(&kid); err != nil || kid != "k1" {
		t.Errorf("jwk: %q, %v", kid, err)
	}
}

// 最新のデータベースに対しては何もしない。
func TestMigrateTwiceIsNoop(t *testing.T) {
	db := pythonHeadDatabase(t)
	before := dumpSchema(t, db)

	if applied := migrate(t, db); len(applied) != 0 {
		t.Errorf("適用したリビジョン: %v", applied)
	}
	if applied := migrate(t, db); len(applied) != 0 {
		t.Errorf("2 回目に適用したリビジョン: %v", applied)
	}
	assertSameSchema(t, before, dumpSchema(t, db))
}

// Go 版が作ったデータベースを、Python 版がそのまま使える（Python 版に戻せる）。
func TestPythonAcceptsGoDatabase(t *testing.T) {
	ctx := context.Background()
	db := newDatabase(t)
	migrate(t, db)
	before := dumpSchema(t, db)

	out := alembic(t, db, "current")
	if !strings.Contains(out, "66903eddbbb9 (head)") {
		t.Errorf("alembic current: %s", out)
	}
	alembic(t, db, "upgrade", "head")

	assertSameSchema(t, before, dumpSchema(t, db))
	assertRevision(t, ctx, db, "66903eddbbb9")
}

// 知らないリビジョンのデータベースは更新しない。
func TestMigrateRejectsUnknownRevision(t *testing.T) {
	ctx := context.Background()
	db := pythonHeadDatabase(t)
	pool := connect(t, db)
	if _, err := pool.Exec(ctx, "UPDATE alembic_version SET version_num = 'ffffffffffff'"); err != nil {
		t.Fatal(err)
	}

	if _, err := Migrate(ctx, pool); err == nil || !strings.Contains(err.Error(), "ffffffffffff") {
		t.Errorf("err = %v", err)
	}
}

// --- 補助関数 ---

func newDatabase(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	name := fmt.Sprintf("db%d", dbSerial.Add(1))
	admin := connect(t, "postgres")
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	return name
}

func pythonHeadDatabase(t *testing.T) string {
	t.Helper()
	db := newDatabase(t)
	alembic(t, db, "upgrade", "head")
	return db
}

func connect(t *testing.T, db string) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	host, err := pg.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := pg.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := Connect(ctx, fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", pgUser, pgPassword, host, port.Port(), db), 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func migrate(t *testing.T, db string) []string {
	t.Helper()
	applied, err := Migrate(context.Background(), connect(t, db))
	if err != nil {
		t.Fatal(err)
	}
	return applied
}

// alembic は Python 版のイメージで alembic コマンドを実行し、出力を返す。
func alembic(t *testing.T, db string, args ...string) string {
	t.Helper()
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:    legacyImage,
			Cmd:      append([]string{"alembic"}, args...),
			Networks: []string{pgNet.Name},
			Env: map[string]string{
				"DB_PG_USER":     pgUser,
				"DB_PG_PASSWORD": pgPassword,
				"DB_PG_HOST":     "db",
				"DB_PG_NAME":     db,
			},
			WaitingFor: wait.ForExit().WithExitTimeout(2 * time.Minute),
		},
		Started: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Terminate(ctx)

	logs, err := c.Logs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(logs)
	state, err := c.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if state.ExitCode != 0 {
		t.Fatalf("alembic %v が失敗しました（終了コード %d）:\n%s", args, state.ExitCode, out)
	}
	return string(out)
}

func dumpSchema(t *testing.T, db string) string {
	t.Helper()
	code, r, err := pg.Exec(context.Background(),
		[]string{"pg_dump", "-U", pgUser, "-d", db, "--schema-only", "--no-owner"},
		tcexec.Multiplexed())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("pg_dump が失敗しました: %s", buf.String())
	}
	// 新しい pg_dump は、実行ごとに異なるキーの \restrict 行を出力するので除く
	var lines []string
	for _, l := range strings.Split(buf.String(), "\n") {
		if strings.HasPrefix(l, `\restrict`) || strings.HasPrefix(l, `\unrestrict`) {
			continue
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

func assertSameSchema(t *testing.T, want, got string) {
	t.Helper()
	if want == got {
		return
	}
	wl, gl := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(wl) || i < len(gl); i++ {
		var w, g string
		if i < len(wl) {
			w = wl[i]
		}
		if i < len(gl) {
			g = gl[i]
		}
		if w != g {
			t.Fatalf("スキーマが一致しません（%d 行目）\nPython: %q\nGo:     %q", i+1, w, g)
		}
	}
}

func assertRevision(t *testing.T, ctx context.Context, db, want string) {
	t.Helper()
	got, err := CurrentRevision(ctx, connect(t, db))
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("リビジョン: got %s, want %s", got, want)
	}
}

func getenvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
