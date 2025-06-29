# auth
セキュリティ意識の高い会社内で利用可能な、OIDC対応認証アプリケーション。

## 概要
OpenID Connect (OIDC) 1.0仕様に準拠した認証アプリケーションサーバーの要件定義書です。

## 技術スタック

### フロントエンド
- **React 18** - モダンなUIライブラリ
- **TypeScript** - 型安全性
- **Vite** - 高速な開発サーバー
- **Tailwind CSS** - ユーティリティファーストCSS
- **React Router** - クライアントサイドルーティング

### バックエンド
- **Go 1.21** - 高性能な言語
- **Gin** - 軽量で高速なWebフレームワーク
- **PostgreSQL** - リレーショナルデータベース
- **JWT** - トークンベース認証
- **Swagger** - API文書化

### 開発環境
- **Docker & Docker Compose** - コンテナ化
- **DevContainer** - VS Code開発環境
- **Air** - Go hot reload
- **pgAdmin** - データベース管理

## 開発環境のセットアップ

### VS Code DevContainer を使用（推奨）

1. VS Code と Dev Containers 拡張機能をインストール
2. リポジトリをクローン
3. VS Code でフォルダーを開く
4. 「Reopen in Container」を選択
5. 初回セットアップが自動実行されます

### 手動セットアップ

必要な依存関係：
- Docker & Docker Compose
- Go 1.21+
- Node.js 18+
- PostgreSQL 15+

```bash
# リポジトリをクローン
git clone https://github.com/IT-TEPPEN/auth.git
cd auth

# 環境変数ファイルをコピー
cp .env.example .env

# Dockerサービスを起動
make docker-up

# 依存関係をインストール
make setup

# 開発サーバーを起動
make dev
```

## 利用可能なコマンド

```bash
# 開発環境のセットアップ
make setup

# 開発サーバーを起動（バックエンド + フロントエンド）
make dev

# バックエンドのみ起動
make dev-backend

# フロントエンドのみ起動
make dev-frontend

# アプリケーションをビルド
make build

# テストを実行
make test

# Dockerサービスを起動
make docker-up

# Dockerサービスを停止
make docker-down

# データベースマイグレーション
make migrate-up
make migrate-down

# Swagger文書を生成
make swagger

# コードフォーマット・リント
make lint

# 利用可能なコマンドを表示
make help
```

## アクセス情報

開発環境でのアクセス先：

- **フロントエンド**: http://localhost:3000
- **バックエンドAPI**: http://localhost:8080
- **Swagger UI**: http://localhost:8080/swagger/index.html
- **pgAdmin**: http://localhost:8081
  - Email: admin@auth.local
  - Password: admin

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

## データベーススキーマ

初期データベーススキーマには以下のテーブルが含まれます：

- `clients` - OAuthクライアント情報
- `users` - ユーザー情報
- `authorization_codes` - 認証コード（一時的）
- `access_tokens` - アクセストークン
- `refresh_tokens` - リフレッシュトークン
- `user_consents` - ユーザー同意情報

## 開発用データ

開発環境では以下のテストデータが利用できます：

**テストクライアント:**
- Client ID: `test-client`
- Client Secret: `test-secret`

**テストユーザー:**
- Username: `admin` / Password: `admin123`
- Username: `testuser` / Password: `test123`

## OIDC要件

### 必須エンドポイント

#### 1. Authorization Endpoint
- **パス**: `/v1/auth`
- **メソッド**: GET
- **目的**: 認証リクエストを処理し、ユーザーの同意を取得
- **パラメータ**:
  - `response_type` (必須): `code` または `id_token`
  - `client_id` (必須): クライアントアプリケーションの識別子
  - `redirect_uri` (必須): 認証後のリダイレクト先URL
  - `scope` (必須): 要求するスコープ（`openid`含む）
  - `state` (推奨): CSRF攻撃防止用のランダム値
  - `nonce` (推奨): リプレイ攻撃防止用のランダム値

#### 2. Token Endpoint
- **パス**: `/v1/token`
- **メソッド**: POST
- **目的**: 認証コードをアクセストークンとIDトークンに交換
- **パラメータ**:
  - `grant_type` (必須): `authorization_code`
  - `code` (必須): 認証エンドポイントから取得したコード
  - `redirect_uri` (必須): 認証時と同じリダイレクトURI
  - `client_id` (必須): クライアントID
  - `client_secret` (必須): クライアントシークレット

#### 3. UserInfo Endpoint
- **パス**: `/v1/userinfo`
- **メソッド**: GET
- **目的**: アクセストークンを使用してユーザー情報を取得
- **認証**: Bearer token (アクセストークン)
- **レスポンス**: ユーザーのクレーム情報（JSON形式）

#### 4. Discovery Endpoint
- **パス**: `/.well-known/openid-configuration`
- **メソッド**: GET
- **目的**: OIDC プロバイダーの設定情報を提供
- **レスポンス**: メタデータ（エンドポイントURL、サポートする仕様等）

#### 5. JWKS Endpoint
- **パス**: `/.well-known/jwks.json`
- **メソッド**: GET
- **目的**: IDトークンの署名検証用の公開鍵セットを提供
- **レスポンス**: JSON Web Key Set (JWKS)

#### 6. Logout Endpoint (オプション)
- **パス**: `/v1/logout`
- **メソッド**: GET/POST
- **目的**: セッションの終了とログアウト処理

### 認証フロー

#### Authorization Code Flow
1. クライアントが認証エンドポイントにリダイレクト
2. ユーザーが認証情報を入力
3. 認証サーバーが認証コードを発行してクライアントにリダイレクト
4. クライアントが認証コードをトークンエンドポイントに送信
5. 認証サーバーがアクセストークンとIDトークンを返却

### セキュリティ要件

#### 必須セキュリティ機能
- **HTTPS**: 全ての通信でHTTPS使用必須（社内利用の場合は例外あり）
- **CSRF保護**: stateパラメータによるCSRF攻撃防止
- **リプレイ攻撃防止**: nonceパラメータの使用
- **クライアント認証**: client_secretまたはJWT認証
- **トークン有効期限**: アクセストークンとIDトークンの適切な有効期限設定

#### IDトークン要件
- **署名**: JWS (JSON Web Signature) による署名必須
- **必須クレーム**:
  - `iss` (Issuer): 発行者
  - `sub` (Subject): ユーザー識別子
  - `aud` (Audience): クライアントID
  - `exp` (Expiration): 有効期限
  - `iat` (Issued At): 発行時刻
  - `nonce`: リクエスト時のnonce値

### データベース要件

#### クライアント管理
- クライアントID、シークレットの管理
- リダイレクトURIの検証
- スコープ権限の管理

#### ユーザー管理
- ユーザー認証情報の安全な保存
- ユーザープロファイル情報の管理
- 同意管理（スコープ別）

#### セッション管理
- 認証コードの一時保存（短時間有効）
- アクセストークンの管理
- リフレッシュトークンの管理（オプション）

### API仕様詳細

#### 成功レスポンス例

**Token Endpoint Success Response:**
```json
{
  "access_token": "SlAV32hkKG",
  "token_type": "Bearer",
  "expires_in": 3600,
  "id_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "8xLOxBtZp8" // オプション
}
```

**UserInfo Endpoint Response:**
```json
{
  "sub": "248289761001",
  "name": "Jane Doe",
  "email": "janedoe@example.com",
  "email_verified": true
}
```

#### エラーレスポンス例
```json
{
  "error": "invalid_request",
  "error_description": "Missing required parameter: client_id"
}
```

### 実装ガイドライン

#### 技術スタック推奨
- **JWT ライブラリ**: IDトークンの生成・検証
- **暗号化ライブラリ**: パスワードハッシュ化、セッション暗号化
- **データベース**: クライアント・ユーザー情報の永続化
- **HTTPSサポート**: TLS 1.2以上

#### パフォーマンス要件
- 認証レスポンス時間: 2秒以内
- トークン発行時間: 1秒以内
- 同時接続数: 1000セッション対応

#### ログ・監査要件
- 認証試行の記録
- トークン発行・使用の記録
- エラー・セキュリティイベントの記録

## 参照仕様
- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [OAuth 2.0 RFC 6749](https://tools.ietf.org/html/rfc6749)
- [JSON Web Token (JWT) RFC 7519](https://tools.ietf.org/html/rfc7519)
- [JSON Web Signature (JWS) RFC 7515](https://tools.ietf.org/html/rfc7515)
