// Package config は、環境変数からサーバーの設定を読み込む。
//
// 環境変数の名前は現行の Python 版（IT-TEPPEN/authentication の auth-api）に合わせている。
// 一覧は docs/api/legacy/README.md を参照。
package config

import "os"

// Config はサーバーの設定。
type Config struct {
	// Port は待ち受けるポート番号。
	Port string
	// FrontendDir は、ビルド済みのフロントエンドを置くディレクトリ。
	// 空なら静的ファイルは配信しない。
	FrontendDir string
}

// Load は環境変数から設定を読み込む。
func Load() Config {
	return Config{
		Port:        getenv("PORT", "8080"),
		FrontendDir: getenv("FRONTEND_DIR", "./frontend/dist"),
	}
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
