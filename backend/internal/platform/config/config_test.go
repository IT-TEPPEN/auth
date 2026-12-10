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

func TestEnvDefaultsToProduction(t *testing.T) {
	t.Setenv("APP_ENV", "")
	c := Load()
	if c.Env != Production || c.IsDevelopment() || c.Check() != nil {
		t.Errorf("Env = %q, IsDevelopment = %v, Check = %v", c.Env, c.IsDevelopment(), c.Check())
	}
}

func TestEnvDevelopment(t *testing.T) {
	t.Setenv("APP_ENV", Development)
	c := Load()
	if !c.IsDevelopment() || c.Check() != nil {
		t.Errorf("IsDevelopment = %v, Check = %v", c.IsDevelopment(), c.Check())
	}
}

// A typo must stop the server rather than run with production's settings loosened or not.
func TestEnvRejectsOtherValues(t *testing.T) {
	for _, v := range []string{"dev", "Development", "prod", "staging"} {
		t.Setenv("APP_ENV", v)
		c := Load()
		if c.Check() == nil || c.IsDevelopment() {
			t.Errorf("APP_ENV=%s: Check = nil or IsDevelopment", v)
		}
	}
}
