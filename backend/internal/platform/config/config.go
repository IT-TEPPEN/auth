// Package config reads the server settings from environment variables.
// Names and defaults match the Python version; see docs/api/legacy/README.md.
package config

import (
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port string
	// LogFormat (LOG_FORMAT) is "text" (default) or "json".
	LogFormat string
	// FrontendDir holds the built frontend. Empty disables static files.
	FrontendDir string
	// LegacyDatabaseURL (LEGACY_DATABASE_URL) is the Python version's database. When set, the
	// server copies its data at startup if its own database is still empty.
	LegacyDatabaseURL string
	// DatabaseURL is empty if not configured.
	DatabaseURL string
	// AdminEmail and AdminPassword define the startup admin (APP_ADMIN_EMAIL / APP_ADMIN_PASSWORD). Empty AdminEmail skips it.
	AdminEmail    string
	AdminPassword string

	// CORSAllowedOrigins are the browser origins allowed to call the API (CORS_ALLOWED_ORIGINS,
	// comma-separated, without a trailing slash). Unset means every origin ("*").
	CORSAllowedOrigins []string

	Token TokenConfig
	Mail  MailConfig
}

type TokenConfig struct {
	// JWT_ISS
	Issuer string
	// ACCESS_TOKEN_LIMIT, in minutes
	AccessTokenLifetime time.Duration
	// REFRESH_TOKEN_LIMIT, in minutes
	RefreshTokenLifetime time.Duration
	// SECRET_KEY_LIFESPAN, in minutes: how long a signing key is used
	KeyLifespan time.Duration
	// ALLOWED_APPLICATION_HOSTS (comma-separated): the applications that may receive tokens.
	// Empty allows every application.
	AllowedApplicationHosts []string
}

type MailConfig struct {
	// APP_NAME, prefixed to the subject
	AppName string
	// MAIL_FROM
	From string
	// SMTP_HOST / SMTP_PORT. Without SMTPHost or From, emails are logged instead of sent.
	SMTPHost string
	SMTPPort string
	// SMTP_TLS_VERIFY. Defaults to false because the Python version does not verify certificates.
	SMTPTLSVerify bool
	// ADMIN_MAILING_LIST, shown at the end of the body
	AdminContact string
	// AP_HOST, used in email links
	APHost string
}

func Load() Config {
	return Config{
		LogFormat:          os.Getenv("LOG_FORMAT"),
		Port:               getenv("PORT", "8080"),
		FrontendDir:        getenv("FRONTEND_DIR", "./frontend/dist"),
		LegacyDatabaseURL:  os.Getenv("LEGACY_DATABASE_URL"),
		DatabaseURL:        databaseURL(),
		AdminEmail:         os.Getenv("APP_ADMIN_EMAIL"),
		AdminPassword:      os.Getenv("APP_ADMIN_PASSWORD"),
		CORSAllowedOrigins: corsOrigins(),
		Token: TokenConfig{
			Issuer:                  os.Getenv("JWT_ISS"),
			AccessTokenLifetime:     minutes("ACCESS_TOKEN_LIMIT", 60),
			RefreshTokenLifetime:    minutes("REFRESH_TOKEN_LIMIT", 10080),
			KeyLifespan:             minutes("SECRET_KEY_LIFESPAN", 1440),
			AllowedApplicationHosts: list("ALLOWED_APPLICATION_HOSTS"),
		},
		Mail: MailConfig{
			AppName:       getenv("APP_NAME", "共通認証アプリ"),
			From:          os.Getenv("MAIL_FROM"),
			SMTPHost:      os.Getenv("SMTP_HOST"),
			SMTPPort:      getenv("SMTP_PORT", "25"),
			SMTPTLSVerify: os.Getenv("SMTP_TLS_VERIFY") == "true",
			AdminContact:  os.Getenv("ADMIN_MAILING_LIST"),
			APHost:        os.Getenv("AP_HOST"),
		},
	}
}

// list reads a comma-separated variable, dropping blank items.
func list(name string) []string {
	var out []string
	for _, item := range strings.Split(os.Getenv(name), ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func corsOrigins() []string {
	origins := list("CORS_ALLOWED_ORIGINS")
	for i, o := range origins {
		origins[i] = strings.TrimRight(o, "/")
	}
	if len(origins) == 0 {
		return []string{"*"}
	}
	return origins
}

// databaseURL prefers DB_PG_USER / DB_PG_PASSWORD / DB_PG_HOST / DB_PG_NAME as the Python version does
// (DB_PG_HOST may include a port) and falls back to DATABASE_URL used in development.
func databaseURL() string {
	host := os.Getenv("DB_PG_HOST")
	if host == "" {
		return os.Getenv("DATABASE_URL")
	}
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("DB_PG_USER"), os.Getenv("DB_PG_PASSWORD")),
		Host:   host,
		Path:   "/" + os.Getenv("DB_PG_NAME"),
	}
	return u.String()
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func minutes(key string, fallback int) time.Duration {
	n, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		n = fallback
	}
	return time.Duration(n) * time.Minute
}
