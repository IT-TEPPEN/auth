// Package config は、環境変数からサーバーの設定を読み込む。
//
// 環境変数の名前は現行の Python 版（IT-TEPPEN/authentication の auth-api）に合わせている。
// 一覧は docs/api/legacy/README.md を参照。
package config

import (
	"net/url"
	"os"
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
}

// Load は環境変数から設定を読み込む。
func Load() Config {
	return Config{
		Port:          getenv("PORT", "8080"),
		FrontendDir:   getenv("FRONTEND_DIR", "./frontend/dist"),
		DatabaseURL:   databaseURL(),
		AdminEmail:    os.Getenv("APP_ADMIN_EMAIL"),
		AdminPassword: os.Getenv("APP_ADMIN_PASSWORD"),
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
