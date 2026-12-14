package config

import (
	"strings"
	"testing"
)

func TestDatabaseURLFromDBPGEnv(t *testing.T) {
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

func TestIssuerURL(t *testing.T) {
	for _, tc := range []struct {
		env, allowHTTP, url string
		ok                  bool
	}{
		{Production, "", "", true}, // unset: the standard format is off
		{Production, "", "https://auth.example.internal", true},
		{Production, "", "https://auth.example.internal:8443/auth", true},
		{Production, "", "http://auth.example.internal", false},
		{Development, "", "http://localhost:8000", true},
		{Development, "", "https://auth.example.internal", true},
		{Production, "", "https://auth.example.internal/", false},
		{Production, "", "https://auth.example.internal?a=1", false},
		{Production, "", "https://auth.example.internal#x", false},
		{Production, "", "https://user@auth.example.internal", false},
		{Production, "", "auth.example.internal", false},
		{Production, "", "https://", false},
		{Development, "", "ftp://auth.example.internal", false},
		{Production, "true", "http://auth.example.internal", true},
		{Production, "yes", "http://auth.example.internal", false}, // only "true" allows it
		{Production, "true", "ftp://auth.example.internal", false},
	} {
		t.Setenv("APP_ENV", tc.env)
		t.Setenv("ALLOW_HTTP_URLS", tc.allowHTTP)
		t.Setenv("ISSUER_URL", tc.url)
		c := Load()
		if c.Token.IssuerURL != tc.url {
			t.Errorf("IssuerURL = %q", c.Token.IssuerURL)
		}
		if err := c.Check(); (err == nil) != tc.ok {
			t.Errorf("APP_ENV=%s ALLOW_HTTP_URLS=%s ISSUER_URL=%q: Check = %v", tc.env, tc.allowHTTP, tc.url, err)
		}
	}
}

func TestLocalKMSKey(t *testing.T) {
	const key = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=" // 32 bytes
	for _, tc := range []struct {
		env, key string
		ok       bool
	}{
		{Production, "", true},
		{Development, key, true},
		{Production, key, false},                         // the key sits next to the data: never in production
		{Development, "AAECAwQFBgcICQoLDA0ODw==", false}, // 16 bytes
		{Development, "not base64!", false},
	} {
		t.Setenv("KMS_KEY_ID", "")
		t.Setenv("APP_ENV", tc.env)
		t.Setenv("LOCAL_KMS_KEY", tc.key)
		err := Load().Check()
		if (err == nil) != tc.ok {
			t.Errorf("APP_ENV=%s LOCAL_KMS_KEY=%q: Check = %v", tc.env, tc.key, err)
		}
		if err != nil && tc.key != "" && strings.Contains(err.Error(), tc.key) {
			t.Errorf("the key is in the error: %v", err)
		}
	}
}

func TestKMSKeyID(t *testing.T) {
	t.Setenv("APP_ENV", Development)
	t.Setenv("KMS_KEY_ID", "alias/auth")
	t.Setenv("LOCAL_KMS_KEY", "")
	c := Load()
	if c.KMS.KeyID != "alias/auth" || c.Check() != nil {
		t.Errorf("KeyID = %q, Check = %v", c.KMS.KeyID, c.Check())
	}
	// Two master keys would leave it unclear which one protects the data.
	t.Setenv("LOCAL_KMS_KEY", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	if err := Load().Check(); err == nil {
		t.Error("both keys accepted")
	}
}
