// Package config reads the server settings from environment variables.
// Existing deployments set these names: renaming one or changing a default breaks them.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
)

// The values of APP_ENV.
const (
	Production  = "production"
	Development = "development"
)

type Config struct {
	// Env (APP_ENV) is Production (default) or Development. Development allows what must never run
	// in production, such as an http issuer (ADR-020) or a local key in place of KMS. Check rejects
	// other values, so that a typo does not loosen production.
	Env string
	// AllowHTTPURLs (ALLOW_HTTP_URLS=true) allows http for ISSUER_URL, the API identifiers and
	// the apps' URLs (ADR-020, ADR-025, ADR-026) outside development too, for a network that serves them over http.
	AllowHTTPURLs bool
	// APIAuthRequired (API_AUTH_REQUIRED=true) refuses reading users and organizations without
	// authentication (ADR-010 §3). Off by default: existing applications read them so.
	APIAuthRequired bool
	Port            string
	// LogFormat (LOG_FORMAT) is "json" (default) or "text".
	LogFormat string
	// FrontendDir holds the built frontend. Empty disables static files.
	FrontendDir string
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
	// KMS seals the standard-format signing keys (KMS_KEY_ID, ADR-021).
	KMS     KMSConfig
	Secrets SecretsConfig
	OIDC    OIDCConfig
	// TemporaryTokensEnabled (TEMPORARY_TOKENS_ENABLED=true) issues tokens for an app to hand to others,
	// and tells APIs what they allow (ADR-015). Off by default, while they are being built.
	TemporaryTokensEnabled bool
}

// OIDCConfig is single sign-on with OIDC (ADR-010 §2). The JWKS is served whatever the switch: the
// standard-format tokens of system users are verified with it too.
type OIDCConfig struct {
	// Enabled (OIDC_ENABLED=true) serves the OIDC routes. Off by default: while they are being
	// built, no route of theirs is served.
	Enabled bool
	// PKCEOptionalClients (OIDC_PKCE_OPTIONAL_CLIENTS, comma-separated client_ids) are the
	// confidential apps that may leave PKCE out: the clients of the OpenID conformance tests, most
	// of which send none (ADR-010 §2). Check refuses it outside development.
	PKCEOptionalClients []string
}

// KMSConfig chooses the master key of envelope encryption (ADR-021 §5). With none set, nothing
// that needs it can start.
type KMSConfig struct {
	// KeyID is the AWS KMS key: key ID, key ARN, alias name or alias ARN. The region and
	// credentials come from the AWS defaults (on ECS, AWS_REGION and the task role).
	KeyID string
	// LocalKey (LOCAL_KMS_KEY) is a master key in base64 for development and tests: 32 bytes,
	// e.g. `openssl rand -base64 32`. Check refuses it outside development, because the key sits
	// next to the data it protects. Both master keys use it in development.
	LocalKey string
}

func (k KMSConfig) isSet() bool { return k.KeyID != "" || k.LocalKey != "" }

// SecretsConfig is the secrets service (ADR-016) and the groups (ADR-022).
type SecretsConfig struct {
	// Enabled (SECRETS_ENABLED=true) serves them. Off by default: while they are being built, no
	// route or screen of theirs is served.
	Enabled bool
	// KMS seals the secrets: SECRETS_KMS_KEY_ID, a key apart from the signing keys' KMS_KEY_ID, so
	// that disabling it stops only the secrets (ADR-016 §3).
	KMS KMSConfig
}

type TokenConfig struct {
	// JWT_ISS: the iss of the legacy tokens, which stay as they are (ADR-020).
	Issuer string
	// IssuerURL (ISSUER_URL) is the iss of the standard tokens and the OIDC issuer: an https URL
	// without query, fragment or trailing slash; http only where HTTPAllowed (Check). Required.
	IssuerURL string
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
	// SMTP_TLS_VERIFY. Off by default, so that existing deployments keep sending (docs/follow-ups.md).
	SMTPTLSVerify bool
	// ADMIN_MAILING_LIST, shown at the end of the body
	AdminContact string
	// AP_HOST, used in email links
	APHost string
}

func Load() Config {
	return Config{
		Env:                env(),
		AllowHTTPURLs:      os.Getenv("ALLOW_HTTP_URLS") == "true",
		APIAuthRequired:    os.Getenv("API_AUTH_REQUIRED") == "true",
		LogFormat:          os.Getenv("LOG_FORMAT"),
		Port:               getenv("PORT", "8080"),
		FrontendDir:        getenv("FRONTEND_DIR", "./frontend/dist"),
		DatabaseURL:        databaseURL(),
		AdminEmail:         os.Getenv("APP_ADMIN_EMAIL"),
		AdminPassword:      os.Getenv("APP_ADMIN_PASSWORD"),
		CORSAllowedOrigins: corsOrigins(),
		Token: TokenConfig{
			Issuer:                  os.Getenv("JWT_ISS"),
			IssuerURL:               os.Getenv("ISSUER_URL"),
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
		KMS: KMSConfig{
			KeyID:    os.Getenv("KMS_KEY_ID"),
			LocalKey: os.Getenv("LOCAL_KMS_KEY"),
		},
		Secrets: SecretsConfig{
			Enabled: os.Getenv("SECRETS_ENABLED") == "true",
			KMS: KMSConfig{
				KeyID:    os.Getenv("SECRETS_KMS_KEY_ID"),
				LocalKey: os.Getenv("LOCAL_KMS_KEY"),
			},
		},
		OIDC: OIDCConfig{
			Enabled:             os.Getenv("OIDC_ENABLED") == "true",
			PKCEOptionalClients: list("OIDC_PKCE_OPTIONAL_CLIENTS"),
		},
		TemporaryTokensEnabled: os.Getenv("TEMPORARY_TOKENS_ENABLED") == "true",
	}
}

// env treats an empty APP_ENV as unset.
func env() string {
	if v := os.Getenv("APP_ENV"); v != "" {
		return v
	}
	return Production
}

func (c Config) IsDevelopment() bool { return c.Env == Development }

// HTTPAllowed reports whether ISSUER_URL, the API identifiers and the apps' URLs may be http.
func (c Config) HTTPAllowed() bool { return c.IsDevelopment() || c.AllowHTTPURLs }

// Check reports a setting the server must not start with.
func (c Config) Check() error {
	if c.Env != Production && c.Env != Development {
		return fmt.Errorf("APP_ENV は %s か %s にしてください（%q）", Production, Development, c.Env)
	}
	if c.Token.IssuerURL == "" {
		return errors.New("ISSUER_URL を設定してください（認証アプリの公開 URL。標準形式のトークンの iss と、API の識別子になる）")
	}
	if err := checkIssuerURL(c.Token.IssuerURL, c.HTTPAllowed()); err != nil {
		return fmt.Errorf("ISSUER_URL が正しくありません（%q）: %w", c.Token.IssuerURL, err)
	}
	if c.KMS.KeyID != "" && c.KMS.LocalKey != "" {
		return errors.New("KMS_KEY_ID と LOCAL_KMS_KEY は、どちらか 1 つだけを設定してください")
	}
	if c.KMS.LocalKey != "" {
		if !c.IsDevelopment() {
			return errors.New("LOCAL_KMS_KEY は APP_ENV=development のときだけ使えます")
		}
		// The value is a key: it is not put in the message.
		if _, err := local.ParseKey(c.KMS.LocalKey); err != nil {
			return fmt.Errorf("LOCAL_KMS_KEY が正しくありません: %w", err)
		}
	}
	if len(c.OIDC.PKCEOptionalClients) > 0 && !c.IsDevelopment() {
		return errors.New("OIDC_PKCE_OPTIONAL_CLIENTS は APP_ENV=development のときだけ使えます")
	}
	return c.checkSecrets()
}

func (c Config) checkSecrets() error {
	s := c.Secrets
	if s.KMS.KeyID != "" && s.KMS.LocalKey != "" {
		return errors.New("SECRETS_KMS_KEY_ID と LOCAL_KMS_KEY は、どちらか 1 つだけを設定してください")
	}
	if s.KMS.KeyID != "" && s.KMS.KeyID == c.KMS.KeyID {
		return errors.New("SECRETS_KMS_KEY_ID には、KMS_KEY_ID（署名の鍵）とは別の鍵を設定してください")
	}
	if s.Enabled && !s.KMS.isSet() {
		return errors.New("SECRETS_ENABLED=true のときは、SECRETS_KMS_KEY_ID を設定してください（APP_ENV=development では LOCAL_KMS_KEY でもよい）")
	}
	return nil
}

// checkIssuerURL follows OIDC Discovery 1.0 §3: https, no query or fragment. A trailing slash is
// refused because iss is compared as a string and "https://a/" is not "https://a".
func checkIssuerURL(raw string, httpAllowed bool) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	switch {
	case u.Scheme != "https" && !(httpAllowed && u.Scheme == "http"):
		return errors.New("https の URL にしてください（http は APP_ENV=development か ALLOW_HTTP_URLS=true のときだけ）")
	case u.Host == "" || u.User != nil:
		return errors.New("ホスト名だけを書いてください（ユーザー名などは付けない）")
	case u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(raw, "#"):
		return errors.New("クエリやフラグメントは付けないでください")
	case strings.HasSuffix(raw, "/"):
		return errors.New("末尾の / は付けないでください")
	}
	return nil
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

// databaseURL prefers DB_PG_USER / DB_PG_PASSWORD / DB_PG_HOST / DB_PG_NAME, which deployments set
// (DB_PG_HOST may include a port), and falls back to DATABASE_URL used in development.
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
