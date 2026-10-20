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

Go 版は新しいスキーマを使い、切り替えるときに Python 版のデータベースからデータを移す（`server import-legacy`）。
スキーマの設計、Python 版との対応表、切り替えの手順は [docs/database](./docs/database/) を参照。

### 手元で試す

Docker が必要。

```bash
docker build -t auth-go:local backend
git clone https://github.com/IT-TEPPEN/authentication.git
cd authentication/api-tester
pip install -r requirements.txt
TARGET_IMAGE=auth-go:local pytest -n 4
```
