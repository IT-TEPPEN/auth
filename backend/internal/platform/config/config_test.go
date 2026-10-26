package config

import "testing"

func TestDatabaseURLFromPythonCompatibleEnv(t *testing.T) {
	t.Setenv("DB_PG_USER", "user")
	t.Setenv("DB_PG_PASSWORD", "p@ss:word")
	t.Setenv("DB_PG_HOST", "db:5433")
	t.Setenv("DB_PG_NAME", "testdb")
	t.Setenv("DATABASE_URL", "postgres://ignored")

	got := Load().DatabaseURL
	want := "postgres://user:p%40ss%3Aword@db:5433/testdb"
	if got != want {
		t.Errorf("DatabaseURL = %s, want %s", got, want)
	}
}

func TestDatabaseURLFallsBackToDATABASE_URL(t *testing.T) {
	t.Setenv("DB_PG_HOST", "")
	t.Setenv("DATABASE_URL", "postgres://a:b@localhost:5432/auth_db?sslmode=disable")

	if got := Load().DatabaseURL; got != "postgres://a:b@localhost:5432/auth_db?sslmode=disable" {
		t.Errorf("DatabaseURL = %s", got)
	}
}
