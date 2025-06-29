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

## CI/CD パイプライン

GitHub Actionsを使用した自動テスト・ビルド・デプロイメントが設定されています。

### 機能
- **自動テスト**: プルリクエスト・プッシュ時に実行
- **自動ビルド**: フロントエンド・バックエンドの自動ビルド
- **Docker イメージビルド**: Docker Hub への自動プッシュ

### セットアップと確認

```bash
# ローカルでCI/CDパイプラインを確認
./scripts/verify-ci-cd.sh

# Docker Hubシークレット設定（GitHub リポジトリ設定で）
# DOCKER_USERNAME: Docker Hub ユーザー名  
# DOCKER_PASSWORD: Docker Hub パスワード/トークン
```

詳細な設定方法は [CI/CD Setup Guide](./docs/ci-cd-setup.md) を参照してください。

## 参照仕様
- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [OAuth 2.0 RFC 6749](https://tools.ietf.org/html/rfc6749)
- [JSON Web Token (JWT) RFC 7519](https://tools.ietf.org/html/rfc7519)
- [JSON Web Signature (JWS) RFC 7515](https://tools.ietf.org/html/rfc7515)