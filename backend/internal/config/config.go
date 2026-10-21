// Package config は、環境変数からサーバーの設定を読み込む。
//
// 環境変数の名前と既定値は現行の Python 版（IT-TEPPEN/authentication の auth-api）に合わせている。
// 一覧は docs/api/legacy/README.md を参照。
package config

import (
	"net/url"
	"os"
	"strconv"
	"time"
)

// Config はサーバーの設定。
type Config struct {
	// Port は待ち受けるポート番号。
	Port string
	// FrontendDir は、ビルド済みのフロントエンドを置くディレクトリ。
	// 空なら静的ファイルは配信しない。
	FrontendDir string
	// DatabaseURL は PostgreSQL の接続先（postgres://...）。空なら未設定。
	DatabaseURL string
	// AdminEmail と AdminPassword は、起動時に作る管理者（Python 版の APP_ADMIN_EMAIL / APP_ADMIN_PASSWORD）。
	// AdminEmail が空なら作らない。
	AdminEmail    string
	AdminPassword string

	Token TokenConfig
	Mail  MailConfig
}

// TokenConfig はトークンの設定。
type TokenConfig struct {
	// Issuer はトークンの iss（JWT_ISS）。
	Issuer string
	// AccessTokenLifetime はアクセストークンの有効期間（ACCESS_TOKEN_LIMIT、分）。
	AccessTokenLifetime time.Duration
	// RefreshTokenLifetime はリフレッシュトークンの有効期間（REFRESH_TOKEN_LIMIT、分）。
	RefreshTokenLifetime time.Duration
	// KeyLifespan は、署名鍵を作り直すまでの期間（SECRET_KEY_LIFESPAN、分）。
	KeyLifespan time.Duration
}

// MailConfig はメール送信の設定。
type MailConfig struct {
	// AppName は件名の先頭に付けるアプリ名（APP_NAME）。
	AppName string
	// From は送信元（MAIL_FROM）。
	From string
	// SMTPHost と SMTPPort は SMTP サーバー（SMTP_HOST / SMTP_PORT）。SMTPHost か From が空なら送らずにログに出す。
	SMTPHost string
	SMTPPort string
	// SMTPTLSVerify が true なら、STARTTLS でサーバー証明書を検証する（SMTP_TLS_VERIFY）。
	// Python 版は検証していないため、既定は false。
	SMTPTLSVerify bool
	// AdminContact は本文の末尾に載せる問い合わせ先（ADMIN_MAILING_LIST）。
	AdminContact string
	// APHost はメール本文のリンクのホスト名（AP_HOST）。
	APHost string
}

// Load は環境変数から設定を読み込む。
func Load() Config {
	return Config{
		Port:          getenv("PORT", "8080"),
		FrontendDir:   getenv("FRONTEND_DIR", "./frontend/dist"),
		DatabaseURL:   databaseURL(),
		AdminEmail:    os.Getenv("APP_ADMIN_EMAIL"),
		AdminPassword: os.Getenv("APP_ADMIN_PASSWORD"),
		Token: TokenConfig{
			Issuer:               os.Getenv("JWT_ISS"),
			AccessTokenLifetime:  minutes("ACCESS_TOKEN_LIMIT", 60),
			RefreshTokenLifetime: minutes("REFRESH_TOKEN_LIMIT", 10080),
			KeyLifespan:          minutes("SECRET_KEY_LIFESPAN", 1440),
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

// databaseURL は DB の接続先を組み立てる。
//
// Python 版と同じ DB_PG_USER / DB_PG_PASSWORD / DB_PG_HOST / DB_PG_NAME を優先する。
// DB_PG_HOST は Python 版と同じく「ホスト名」または「ホスト名:ポート」を受け付ける。
// これらがなければ、開発環境で使っている DATABASE_URL をそのまま使う。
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

// minutes は、分で指定された環境変数を読む。読めなければ既定値。
func minutes(key string, fallback int) time.Duration {
	n, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		n = fallback
	}
	return time.Duration(n) * time.Minute
}
