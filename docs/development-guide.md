# 開発ガイド

## 開発環境のセットアップ

### VS Code DevContainer を使用（推奨）

1. 必要なソフトウェア：
   - [VS Code](https://code.visualstudio.com/)
   - [Docker Desktop](https://www.docker.com/products/docker-desktop/)
   - [Dev Containers拡張機能](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)

2. セットアップ手順：
   ```bash
   git clone https://github.com/IT-TEPPEN/auth.git
   cd auth
   ```

3. VS Code でプロジェクトを開く
4. コマンドパレット（Ctrl+Shift+P）を開く
5. 「Dev Containers: Reopen in Container」を実行
6. 初回は自動でセットアップが実行されます（数分かかります）

### 手動セットアップ

```bash
# 依存関係のインストール
make setup

# 開発サーバーの起動
make dev
```

## 利用可能なサービス

開発環境では以下のサービスが利用できます：

| サービス | URL | 説明 |
|---------|-----|------|
| フロントエンド | http://localhost:3000 | Reactアプリケーション |
| バックエンドAPI | http://localhost:8080 | Go APIサーバー |
| Swagger UI | http://localhost:8080/swagger/ | API文書 |
| pgAdmin | http://localhost:8081 | データベース管理 |

### pgAdmin 接続情報

- **URL**: http://localhost:8081
- **Email**: admin@auth.local
- **Password**: admin

データベース接続設定：
- **Host**: postgres
- **Port**: 5432
- **Database**: auth_db
- **Username**: auth_user
- **Password**: auth_password

## 開発コマンド

```bash
# ヘルプを表示
make help

# 依存関係のセットアップ
make setup

# 開発サーバー起動（フロントエンド + バックエンド）
make dev

# バックエンドのみ起動
make dev-backend

# フロントエンドのみ起動
make dev-frontend

# フロントエンドを偽の API で起動（バックエンド不要。?mock-role= でサインイン状態を選ぶ）
make dev-mock

# 配布するイメージ（Go のサーバー + フロントエンド）をビルド
make image

# プロダクション用ビルド
make build

# テスト実行
make test

# リンター実行
make lint

# クリーンアップ
make clean

# Dockerサービス操作
make docker-up
make docker-down
make docker-logs
```

## プロジェクト構造

```
auth/
├── .devcontainer/           # DevContainer設定
│   ├── devcontainer.json    # VS Code DevContainer設定
│   ├── docker-compose.yml   # Docker Compose設定
│   ├── Dockerfile           # 開発環境用Dockerfile
│   └── init-db.sql          # データベース初期化スクリプト
├── backend/                 # Go バックエンド（構成は ADR-007 と docs/backend-architecture.md）
│   ├── cmd/server/          # エントリポイント、コンテキストの組み立て
│   └── internal/
│       ├── account/         # コンテキスト（domain・app・infra・httpapi）
│       ├── session/         # コンテキスト
│       ├── organization/    # コンテキスト
│       ├── platform/        # 技術的な共通部品（設定、DB、マイグレーション、HTTP、メール）
│       ├── legacy/          # Python 版からのデータ移行
│       └── archtest/        # 依存のルールのテスト
├── frontend/                # React フロントエンド
│   ├── src/
│   │   ├── components/      # Reactコンポーネント
│   │   ├── pages/           # ページコンポーネント
│   │   ├── hooks/           # カスタムフック
│   │   ├── utils/           # ユーティリティ
│   │   └── types/           # TypeScript型定義
│   └── public/              # 静的ファイル
├── docs/                    # ドキュメント
├── scripts/                 # スクリプト
├── Makefile                 # ビルド・開発コマンド
└── README.md                # プロジェクト概要
```

## バックエンドの構成とテスト

バックエンドは、境界づけられたコンテキストごとに層（domain・app・infra・httpapi）を分ける（[ADR-007](../adr/007-backend-package-structure.md)）。
層の役割、依存のルール、どこで何を確かめるかは [backend-architecture.md](./backend-architecture.md) を参照。

```bash
cd backend && go test ./...                          # 単体テストと依存のルール（archtest）
cd backend && go test -tags integration ./internal/... # 結合テスト（Docker が必要）
```

## 技術仕様

### バックエンド技術スタック
- **Go 1.27** - プログラミング言語
- **Gin** - Webフレームワーク
- **PostgreSQL** - データベース
- **JWT** - 認証トークン
- **Swagger** - API文書化

### フロントエンド技術スタック
- **React 18** - UIフレームワーク
- **TypeScript** - 型安全なJavaScript
- **Vite** - ビルドツール
- **Tailwind CSS** - CSSフレームワーク
- **React Router** - ルーティング

### 開発ツール
- **Air** - Go ホットリロード
- **ESLint** - JavaScript/TypeScript リンター
- **Prettier** - コードフォーマッター

## OIDC エンドポイント

本アプリケーションは以下のOIDCエンドポイントを提供します：

### 認証関連エンドポイント
- `GET /api/v1/auth` - 認証エンドポイント
- `POST /api/v1/token` - トークンエンドポイント
- `GET /api/v1/userinfo` - ユーザー情報エンドポイント
- `POST /api/v1/logout` - ログアウトエンドポイント

### 発見エンドポイント
- `GET /.well-known/openid-configuration` - OIDC設定情報
- `GET /.well-known/jwks.json` - 公開鍵情報

### 開発用エンドポイント
- `GET /health` - ヘルスチェック
- `GET /swagger/*` - API文書（開発環境のみ）

## デバッグ・トラブルシューティング

### よくある問題

1. **ポートが使用中**: 他のプロセスがポート3000、8080、5432を使用している場合
   ```bash
   # ポート使用状況確認
   lsof -i :3000
   lsof -i :8080
   lsof -i :5432
   ```

2. **Dockerサービスが起動しない**: Docker Desktopが起動していることを確認
   ```bash
   docker ps
   make docker-up
   ```

3. **パッケージ依存関係エラー**:
   ```bash
   # 依存関係を再インストール
   make clean
   make setup
   ```

### ログの確認

```bash
# Dockerサービスのログ
make docker-logs

# 特定のサービスのログ
docker-compose -f .devcontainer/docker-compose.yml logs postgres
docker-compose -f .devcontainer/docker-compose.yml logs pgadmin
```

## 本番デプロイメント

単一サーバーでのデプロイメント例：

```bash
# アプリケーションをビルド
make build

# 環境変数を設定
export DATABASE_URL="postgres://user:pass@localhost:5432/auth_db?sslmode=require"
export JWT_SECRET="your-production-secret"
export GO_ENV="production"

# サーバー起動
./bin/auth-server
```

Go サーバーはAPIエンドポイントとReactアプリケーションの両方を配信します。