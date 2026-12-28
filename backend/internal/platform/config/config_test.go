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
	t.Setenv("ISSUER_URL", "https://auth.example.internal") // required
	t.Setenv("APP_ENV", "")
	c := Load()
	if c.Env != Production || c.IsDevelopment() || c.Check() != nil {
		t.Errorf("Env = %q, IsDevelopment = %v, Check = %v", c.Env, c.IsDevelopment(), c.Check())
	}
}

func TestEnvDevelopment(t *testing.T) {
	t.Setenv("ISSUER_URL", "https://auth.example.internal") // required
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

// Leaving PKCE out is for the conformance tests: neither production nor an http production starts so.
func TestPKCEOptionalClientsOnlyInDevelopment(t *testing.T) {
	t.Setenv("ISSUER_URL", "https://auth.example.internal") // required
	t.Setenv("OIDC_PKCE_OPTIONAL_CLIENTS", "app-1,app-2")
	for _, tc := range []struct {
		env, allowHTTP string
		ok             bool
	}{{Production, "", false}, {Production, "true", false}, {Development, "", true}} {
		t.Setenv("APP_ENV", tc.env)
		t.Setenv("ALLOW_HTTP_URLS", tc.allowHTTP)
		c := Load()
		if got := c.OIDC.PKCEOptionalClients; len(got) != 2 || got[0] != "app-1" || got[1] != "app-2" {
			t.Errorf("PKCEOptionalClients = %v", got)
		}
		if err := c.Check(); (err == nil) != tc.ok {
			t.Errorf("APP_ENV=%s ALLOW_HTTP_URLS=%s: Check = %v", tc.env, tc.allowHTTP, err)
		}
	}
}

func TestIssuerURL(t *testing.T) {
	for _, tc := range []struct {
		env, allowHTTP, url string
		ok                  bool
	}{
		{Production, "", "", false}, // required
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
	t.Setenv("ISSUER_URL", "https://auth.example.internal")    // required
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
	t.Setenv("ISSUER_URL", "https://auth.example.internal") // required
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

func TestSecretsAreOffByDefault(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "")
	if Load().Secrets.Enabled {
		t.Error("enabled without SECRETS_ENABLED")
	}
}

func TestSecretsKey(t *testing.T) {
	t.Setenv("ISSUER_URL", "https://auth.example.internal") // required
	const local = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="
	for _, tc := range []struct {
		name                          string
		env, enabled                  string
		signingKey, secretsKey, local string
		ok                            bool
	}{
		{"off needs no key", Production, "", "", "", "", true},
		{"on in production", Production, "true", "alias/auth", "alias/auth-secrets", "", true},
		{"on without a key", Production, "true", "alias/auth", "", "", false},
		// The signing key alone would mean both are disabled together (ADR-016 §3).
		{"the signing key", Production, "true", "alias/auth", "alias/auth", "", false},
		{"the local key in development", Development, "true", "", "", local, true},
		{"two master keys", Development, "true", "", "alias/auth-secrets", local, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.env)
			t.Setenv("SECRETS_ENABLED", tc.enabled)
			t.Setenv("KMS_KEY_ID", tc.signingKey)
			t.Setenv("SECRETS_KMS_KEY_ID", tc.secretsKey)
			t.Setenv("LOCAL_KMS_KEY", tc.local)
			c := Load()
			if err := c.Check(); (err == nil) != tc.ok {
				t.Errorf("Check = %v", err)
			}
			if c.Secrets.KMS.KeyID != tc.secretsKey || c.Secrets.KMS.LocalKey != tc.local {
				t.Errorf("Secrets.KMS = %+v", c.Secrets.KMS)
			}
		})
	}
}
