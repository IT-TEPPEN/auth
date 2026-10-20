# auth
セキュリティ意識の高い会社内で利用可能な、OIDC対応認証アプリケーション。

## 概要
OpenID Connect (OIDC) 1.0仕様に準拠した認証アプリケーションサーバーの要件定義書です。

## 技術スタック

詳細な技術選定理由については以下のADRを参照してください：
- [ADR-003: Frontend Technology Stack](./adr/003-frontend-technology-stack.md)
- [ADR-004: Backend Technology Stack](./adr/004-backend-technology-stack.md)
- [ADR-005: Development Environment Stack](./adr/005-development-environment-stack.md)

### 主要技術
- **フロントエンド**: React 18 + TypeScript + Vite + Tailwind CSS
- **バックエンド**: Go 1.23 + Gin + PostgreSQL 16
- **開発環境**: Docker + DevContainer + pgAdmin

## 開発環境のセットアップ

詳細なセットアップ手順については [Environment Setup Guide](./docs/environment-setup.md) を参照してください。

### クイックスタート（VS Code DevContainer推奨）

1. VS Code と Dev Containers 拡張機能をインストール
2. リポジトリをクローン
3. VS Code でフォルダーを開く
4. 「Reopen in Container」を選択

### 手動セットアップ

```bash
git clone https://github.com/IT-TEPPEN/auth.git
cd auth
cp .env.example .env
make docker-up
make setup
make dev
```

## アクセス情報

| Service | URL | Description |
|---------|-----|-------------|
| Frontend | http://localhost:3000 | React開発サーバー |
| Backend API | http://localhost:8080 | Go APIサーバー |
| pgAdmin | http://localhost:8081 | データベース管理 |

## 単一サーバーデプロイメント

本アプリケーションは単一サーバーでの動作を前提として設計されています：

1. Reactアプリケーションをビルド (`npm run build`)
2. Goサーバーが静的ファイルとAPIの両方を配信
3. PostgreSQLデータベースと同じサーバーまたは近接サーバーで動作

```bash
# プロダクション用ビルド
make build

# 単一バイナリでサーバー起動
./bin/auth-server
```

## 参照仕様
- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [OAuth 2.0 RFC 6749](https://tools.ietf.org/html/rfc6749)
- [JSON Web Token (JWT) RFC 7519](https://tools.ietf.org/html/rfc7519)
- [JSON Web Signature (JWS) RFC 7515](https://tools.ietf.org/html/rfc7515)
## 現行の Python 版からの移行

Go 版は、現行の Python 版（[IT-TEPPEN/authentication](https://github.com/IT-TEPPEN/authentication)）と同じ API を提供することから始める。

- 現行 API の仕様: [docs/api/legacy](./docs/api/legacy/)
- 正解の動き: `authentication` リポジトリの `api-tester`。HTTP だけで外から検証するテスト集で、Go 版にもそのまま流せる
- CI の「Compatibility test (api-tester)」ジョブが、Go 版のイメージに `api-tester` を流し、何件通ったかを実行結果のサマリーに表示する
  - `IT-TEPPEN/authentication` は private のため、このリポジトリの Secrets に `AUTHENTICATION_REPO_TOKEN`（`authentication` の Contents を読める fine-grained personal access token）が必要。未登録のあいだは、このジョブは警告を出して省略される

### データベース

Python 版のデータベースを、スキーマを変えずにそのまま使える。コンテナを Go 版に差し替えるだけでよい。

- 接続先は Python 版と同じ `DB_PG_USER` / `DB_PG_PASSWORD` / `DB_PG_HOST` / `DB_PG_NAME` で指定する（なければ `DATABASE_URL`）
- 起動時に、Python 版（Alembic）と同じ `alembic_version` テーブルを見て、足りないマイグレーションだけを適用する。
  Python 版で作ったデータベースなら何もしない。`server migrate` でマイグレーションだけを実行することもできる（`make migrate`）
- 適用する SQL（`backend/internal/infrastructure/database/migrations/`）は、Python 版の Alembic のリビジョンを
  `alembic upgrade --sql` で SQL にしたもの。ファイル名の 12 桁はリビジョン ID
- Go 版で作ったデータベースにも、Python 版をそのまま戻せる
- データベースが Go 版の知らないリビジョンのとき（Python 版に新しいマイグレーションを足した後など）は、起動せずにエラーにする

これらは `make test-integration`（CI の「Migration test」）で、PostgreSQL と Python 版のイメージを使って確かめている。
Python 版と Go 版でスキーマ（`pg_dump --schema-only`）が一致すること、Python 版のどのリビジョンからでも Go 版が続きを適用できること、
Go 版で作ったデータベースで Python 版が動くこと、などを検証する。

Python 版に戻せる状態を保つため、移行が終わるまでは **Go 版だけでスキーマを変えない**。
スキーマの変更が必要になったら、Python 版の Alembic にリビジョンを足し、同じ SQL を Go 版にも追加する。

### 手元で試す

Docker が必要。

```bash
docker build -t auth-go:local backend
git clone https://github.com/IT-TEPPEN/authentication.git
cd authentication/api-tester
pip install -r requirements.txt
TARGET_IMAGE=auth-go:local pytest -n 4
```
