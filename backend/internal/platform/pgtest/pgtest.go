//go:build integration

// Package pgtest runs PostgreSQL with Testcontainers for integration tests.
// Run them with `go test -tags integration ./...`; Docker is required.
package pgtest

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const (
	user     = "user"
	password = "password"
)

var (
	pgImage = getenv("POSTGRES_IMAGE", "postgres:16")
)

// Server is a PostgreSQL server; each test gets its own database.
type Server struct {
	container *postgres.PostgresContainer
	serial    atomic.Int64
}

// Start is called from TestMain; call Stop at the end.
func Start(ctx context.Context) (*Server, error) {
	c, err := postgres.Run(ctx, pgImage,
		postgres.WithUsername(user),
		postgres.WithPassword(password),
		postgres.WithDatabase("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, err
	}
	return &Server{container: c}, nil
}

func (s *Server) Stop(ctx context.Context) {
	_ = s.container.Terminate(ctx)
}

func (s *Server) NewDatabase(t *testing.T) string {
	t.Helper()
	name := fmt.Sprintf("db%d", s.serial.Add(1))
	if _, err := s.Connect(t, "postgres").Exec(context.Background(), "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	return name
}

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

// Connect closes the pool when the test ends.
func (s *Server) Connect(t *testing.T, db string) *pgxpool.Pool {
	t.Helper()
	return connect(t, s.URL(t, db))
}

// ConnectOnce is Connect with a single connection: whatever asks for a second one while it holds a
// transaction waits forever, as it would in production once enough requests do so at the same time.
func (s *Server) ConnectOnce(t *testing.T, db string) *pgxpool.Pool {
	t.Helper()
	return connect(t, s.URL(t, db)+"&pool_max_conns=1")
}

func connect(t *testing.T, url string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
