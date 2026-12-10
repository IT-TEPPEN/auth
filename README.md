# auth
セキュリティ意識の高い会社内で利用可能な、OIDC対応認証アプリケーション。

## 概要
OpenID Connect (OIDC) 1.0仕様に準拠した認証アプリケーションサーバーの要件定義書です。

## 技術スタック

詳細な技術選定理由については以下のADRを参照してください：
- [ADR-003: Frontend Technology Stack](./adr/003-frontend-technology-stack.md)
- [ADR-004: Backend Technology Stack](./adr/004-backend-technology-stack.md)
- [ADR-005: Development Environment Stack](./adr/005-development-environment-stack.md)

これからの計画（OIDC によるシングルサインオン、システムユーザー、API の認証必須化）は [ADR-010](./adr/010-oidc-clients-and-api-authentication.md)。認可をこの認証アプリにまとめる構想は [ADR-011](./adr/011-central-authorization.md)。監査ログ・アプリのログ・マスキングは [ADR-012](./adr/012-audit-log-logging-and-masking.md)。監査ログに残す操作の一覧は [docs/audit-log.md](./docs/audit-log.md)。ユーザーの無効化と削除は [ADR-013](./adr/013-user-deactivation-and-deletion.md)。AI エージェント用の認可サーバー（境界 MCP の登録、トークンの交換）は [ADR-015](./adr/015-agent-authorization-server.md)（案）。秘密の保管サービスは [ADR-016](./adr/016-secrets-service.md)（案）。サーバーとライブラリの互換性の方針は [ADR-017](./adr/017-compatibility-policy.md)（案）。何をどの順番で作り、いつ公開するかは [docs/roadmap.md](./docs/roadmap.md)。

### 主要技術
- **フロントエンド**: React 18 + TypeScript + Vite + Tailwind CSS
- **バックエンド**: Go 1.27 + Gin + PostgreSQL 16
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
| Frontend | http://localhost:3000 | Vite の開発サーバー（`/api` は Backend へ転送） |
| Backend API | http://localhost:8080 | Go APIサーバー |
| pgAdmin | http://localhost:8081 | データベース管理 |

## フロントエンド

`frontend/` は Vite + React 19 + React Router + Tailwind CSS 4 の SPA。画面だけの確認とテストには、偽の `/api`（[MSW](https://mswjs.io/)。`src/mocks`）を使うので、バックエンドはいらない。

```bash
cd frontend
npm run dev:mock          # 偽の /api で画面を開く。?mock-role=admin|user|anonymous|unverified|uninitialized でサインイン状態を選ぶ
npm run dev               # 本物の API（既定は localhost:8080。API_TARGET で変更）につなぐ
npm run lint && npm run typecheck
npm test                  # Vitest。画面の単体テスト（偽の /api）
npm run test:e2e          # Playwright。偽の /api の上で画面を通しで操作する
# サーバーとデータベースまで通しで確かめる
docker compose -f e2e/compose.yaml up -d --build --wait
npm run test:e2e:stack
docker compose -f e2e/compose.yaml down -v
```

偽の API の応答（`src/mocks/fixtures.json`）は Go 版の API から取ったもの。

## ほかのアプリ向けのライブラリ（`clients/`）

ほかのアプリが認証アプリと連携するためのライブラリ。サーバーの変更と同じ PR で直す（[ADR-017](./adr/017-compatibility-policy.md) の 5）。

| ライブラリ | パッケージ | 用途 |
| --- | --- | --- |
| [`clients/react-auth`](./clients/react-auth/) | `@teppen/react-auth`（npm） | React の画面。サインインとトークンの取り直し |
| [`clients/fastauth`](./clients/fastauth/) | `teppen-fastauth`（PyPI） | FastAPI の API。トークンの確かめ、システムユーザーのトークンの取得、ユーザーと組織の参照 |

PR のたびに Actions の「Clients」で確かめる。公開はライブラリごとのワークフロー（例：「Publish react-auth」）を `main` で実行して行い、公開に成功したらワークフローがタグ `<ライブラリ名>-v<版>` を付ける。サーバーのリリース（タグ `vX.Y.Z`）とは別に出す。対応する認証アプリの版は、各ライブラリの README に書く。

## デプロイ（1 つのコンテナ）

リポジトリ直下の `Dockerfile` が、フロントエンドをビルドして Go のサーバーと 1 つのイメージにまとめる。
サーバーは `/api` 以下を API として、それ以外を画面（`index.html` とビルドしたファイル）として返すので、
ALB などでパスごとにフロントエンドとバックエンドへ振り分ける必要はない。ポートは 8000。

```bash
docker build -t auth-go:local .
```

設定は環境変数（`DB_PG_*`、`APP_ADMIN_*`、`JWT_ISS` など。一覧は [docs/api](./docs/api/) の「設定」）。例は [`frontend/e2e/compose.yaml`](./frontend/e2e/compose.yaml)。
コンテナを使わない場合は `make build` で `frontend/dist` と `bin/auth-server` を作り、`FRONTEND_DIR` に `frontend/dist` を指定する。

## リリース

Actions の「Release」を `main` で実行し（「Run workflow」でバージョンを指定）、公開する（[`.github/workflows/release.yml`](./.github/workflows/release.yml)）。

1. イメージを 1 回だけビルドする
2. そのイメージで、[apitest](./apitest/)（ほかのアプリとの約束を HTTP で確かめるテスト）を流す
3. 通ったら、同じイメージを Docker Hub の `iteppen/auth` に公開する
4. 公開できたら、そのコミットに git タグ `vX.Y.Z` を付け、GitHub のリリースを作る

タグは公開に成功したあとで付けるので、タグがあれば、その版は必ず公開されている（タグを push しても公開は始まらない）。

- 公開するイメージのタグは `1.2.3`・`1.2`・`1`。`1` や `1.2` を指定すれば、互換を保ったまま修正や機能を受け取れる。`latest` は作らない
- 公開済みのバージョンは上書きしない。`main` に入っていないコミットは公開しない
- 「公開してタグを付ける」を外すと、ビルドと確認だけを行う（試し実行）
- 公開したがタグがない版（タグ付けだけ失敗した場合など）は、同じバージョンでもう一度実行すれば、ビルドと公開を飛ばして、イメージが作られたコミットにタグだけを付ける

### バージョンの付け方

外から使う側（ブラウザの画面・他アプリ・`fastauth` や react-auth などのライブラリ・運用者）から見た互換で決める。

| 上げる番号 | いつ | 例 |
| --- | --- | --- |
| メジャー（`2.0.0`） | 使う側が何かを変えないと動かなくなる | API やトークンの中身の削除・意味の変更、環境変数の削除・改名、切り替えに手作業が要る変更 |
| マイナー（`1.1.0`） | 使う側はそのままで動き、できることが増える | API・画面・トークンの項目・環境変数の追加、データベースのマイグレーション（追加だけ） |
| パッチ（`1.0.1`） | 使う側はそのままで動き、できることも変わらない | 不具合の修正、依存ライブラリの更新 |

- マイグレーションを含む版はマイナー以上にする。1.2.0 からは、1 つ前の版にイメージを戻すだけで戻せるようにする（[ADR-014](./adr/014-rollback-to-previous-version.md)。戻し方は [docs/upgrade.md](./docs/upgrade.md)）。戻せない版は、リリースノートにそう書き、戻すときはデータベースのスナップショットから戻す
- 今の認証の流れを OIDC などに置き換えて、古い API をなくすときに `2.0.0` にする
- 古い使い方をなくす前に、「やめる予定」にしてから最低 3 か月置く（[ADR-017](./adr/017-compatibility-policy.md)。安全を優先するときは短くすることがある）

## 参照仕様
- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [OAuth 2.0 RFC 6749](https://tools.ietf.org/html/rfc6749)
- [JSON Web Token (JWT) RFC 7519](https://tools.ietf.org/html/rfc7519)
- [JSON Web Signature (JWS) RFC 7515](https://tools.ietf.org/html/rfc7515)
## API

- 仕様: [docs/api](./docs/api/)（エンドポイント、エラーの形、設定）。`/openapi.json`・`/docs`・`/redoc` でも見られる
- 実装済み: `/api/auth`（サインアップ、サインイン、サインアウト、リフレッシュ、ユーザー作成、メール検証、パスワード再設定・変更）、`/api/users`、`/api/organizations`（メンバーを含む）、`/api/sites`、`/api/ogp`、`/api/tokens`（他アプリ用トークンとリフレッシュセッション、JWKS）、`/api/v2`（システムユーザー、アクセスキー、システムユーザー用のトークンと一時トークン）
- ほかのアプリとの約束: [apitest](./apitest/)。HTTP だけで外から確かめるテスト集で、CI の「Compatibility test (api-tester)」ジョブ（必須）で流す
  - 項目や API を足すのはよい（テストは足された項目を外して比べる）。消したり意味を変えたりするのはメジャー（「バージョンの付け方」）

### データベース

スキーマの設計は [docs/database](./docs/database/) を参照。

### バックエンドの構成

DDD の層（domain・application・infrastructure・interfaces）と、どこで何を確かめるかは [docs/backend-architecture.md](./docs/backend-architecture.md) を参照。

### 手元で試す

Docker が必要。

```bash
docker build -t auth:local .
cd apitest
pip install -r requirements.txt
pytest -n 4   # TARGET_IMAGE の既定は auth:local
```
