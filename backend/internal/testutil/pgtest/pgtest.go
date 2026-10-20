//go:build integration

// Package pgtest は、統合テスト用に PostgreSQL（と Python 版のイメージ）を Testcontainers で動かす。
//
// テストは `go test -tags integration ./...` で実行する。Docker が必要。
package pgtest

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	user     = "user"
	password = "password"
)

var (
	// LegacyImage は Python 版のイメージ。
	LegacyImage = getenv("LEGACY_IMAGE", "iteppen/auth-back:0.0.16")
	pgImage     = getenv("POSTGRES_IMAGE", "postgres:16")
)

// Server は、テスト用の PostgreSQL。テストごとに別のデータベースを作って使う。
type Server struct {
	container *postgres.PostgresContainer
	network   *testcontainers.DockerNetwork
	serial    atomic.Int64
}

// Start は PostgreSQL を起動する。TestMain から呼び、終わったら Stop する。
func Start(ctx context.Context) (*Server, error) {
	nw, err := network.New(ctx)
	if err != nil {
		return nil, err
	}
	c, err := postgres.Run(ctx, pgImage,
		postgres.WithUsername(user),
		postgres.WithPassword(password),
		postgres.WithDatabase("postgres"),
		postgres.BasicWaitStrategies(),
		network.WithNetwork([]string{"db"}, nw),
	)
	if err != nil {
		_ = nw.Remove(ctx)
		return nil, err
	}
	return &Server{container: c, network: nw}, nil
}

// Stop は PostgreSQL を止める。
func (s *Server) Stop(ctx context.Context) {
	_ = s.container.Terminate(ctx)
	_ = s.network.Remove(ctx)
}

// NewDatabase は空のデータベースを作り、その名前を返す。
func (s *Server) NewDatabase(t *testing.T) string {
	t.Helper()
	name := fmt.Sprintf("db%d", s.serial.Add(1))
	if _, err := s.Connect(t, "postgres").Exec(context.Background(), "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	return name
}

// URL はデータベースの接続先。
func (s *Server) URL(t *testing.T, db string) string {
	t.Helper()
	ctx := context.Background()
	host, err := s.container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := s.container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, port.Port(), db)
}

// Connect はデータベースに接続する。テストの終わりに閉じる。
func (s *Server) Connect(t *testing.T, db string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), s.URL(t, db))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// Alembic は、Python 版のイメージで alembic コマンドを実行し、出力を返す。
// 例: Alembic(t, db, "upgrade", "head") で、Python 版と同じスキーマのデータベースを作る。
func (s *Server) Alembic(t *testing.T, db string, args ...string) string {
	t.Helper()
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:    LegacyImage,
			Cmd:      append([]string{"alembic"}, args...),
			Networks: []string{s.network.Name},
			Env: map[string]string{
				"DB_PG_USER":     user,
				"DB_PG_PASSWORD": password,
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

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
