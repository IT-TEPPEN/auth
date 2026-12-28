# 開発ガイド

開発環境の作り方、よく使うコマンド、テストの流し方。
バックエンドの構成は [backend-architecture.md](./backend-architecture.md)、API と設定は [api](./api/)、リリースは [release.md](./release.md)。

## 開発環境

### VS Code DevContainer（推奨）

1. [VS Code](https://code.visualstudio.com/)・[Docker Desktop](https://www.docker.com/products/docker-desktop/)・[Dev Containers 拡張機能](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers) を入れる
2. リポジトリをクローンし、VS Code で開く
3. 「Dev Containers: Reopen in Container」を実行する（初回は数分かかる）
4. `make setup`（依存関係）、`make dev`（サーバーと画面）

コンテナの中では `APP_ENV=development`・`LOG_FORMAT=text` が設定されている。

### コンテナを使わない場合

Go（`backend/go.mod` の版）、Node.js 22 以上、Docker、Make が要る。

```bash
cp .env.example .env              # 必要なら値を変える
set -a; . ./.env; set +a          # サーバーは .env を自分では読まないので、シェルに読み込む
make docker-up                    # PostgreSQL（localhost:5493）と pgAdmin（.devcontainer/docker-compose.yml）
make setup
make dev
```

DevContainer の中では、同じ設定がコンテナの環境変数で入っているので、`.env` は要らない。

### サービス

| サービス | URL | 説明 |
| --- | --- | --- |
| 画面（Vite） | http://localhost:3000 | `/api` は Go のサーバーへ転送する（`API_TARGET` で変更） |
| Go のサーバー | http://localhost:8080 | API。`/docs`・`/redoc`・`/openapi.json`、`/api/v3/openapi.json` で仕様書 |
| pgAdmin | http://localhost:8054 | `admin@auth.local` / `admin` |
| PostgreSQL | localhost:5493（コンテナの中からは `postgres:5432`） | DB `auth_db`、ユーザー `auth_user` / `auth_password` |

配布するイメージ（`Dockerfile`）は、ポート 8000 で待ち受ける。

## コマンド

```bash
make help              # 一覧
make setup             # 依存関係
make dev               # サーバー（air でホットリロード）と画面
make dev-backend       # サーバーだけ
make dev-frontend      # 画面だけ
make dev-mock          # 画面を偽の API で起動（バックエンド不要。?mock-role= でサインイン状態を選ぶ）
make migrate           # マイグレーションだけを適用（DB_PG_* か DATABASE_URL）
make test              # バックエンドの単体テスト（archtest を含む）と、画面の型チェック・単体テスト
make test-integration  # バックエンドの結合テスト（Docker が必要）
make lint
make build             # frontend/dist と bin/auth-server
make image             # 配布するイメージ（Go のサーバー + 画面）
make docker-up / docker-down / docker-logs
```

## テスト

### バックエンド

```bash
cd backend && go test ./...                      # 単体テストと依存のルール（archtest。ADR-007）
cd backend && go test -tags integration ./...    # 結合テスト（Testcontainers の PostgreSQL）
```

### 画面

`frontend/` は偽の `/api`（[MSW](https://mswjs.io/)。`src/mocks`）を使うので、バックエンドなしで確かめられる。偽の API の応答（`src/mocks/fixtures.json`）は Go の API から取ったもの。

```bash
cd frontend
npm run dev:mock          # 偽の /api で画面を開く。?mock-role=admin|user|anonymous|unverified|uninitialized
npm run dev               # 本物の API（既定は localhost:8080。API_TARGET で変更）につなぐ
npm run lint && npm run typecheck
npm test                  # Vitest。画面の単体テスト（偽の /api）
npm run test:e2e          # Playwright。偽の /api の上で画面を通しで操作する
# サーバーとデータベースまで通しで確かめる
docker compose -f e2e/compose.yaml up -d --build --wait
npm run test:e2e:stack
docker compose -f e2e/compose.yaml down -v
# OpenID の適合性テスト（Basic OP・Config OP）。Conformance の CI とリリースの前にも流す
docker compose -f e2e/conformance/compose.yaml up -d --build --wait
npm run test:conformance
docker compose -f e2e/conformance/compose.yaml down -v
```

### ほかのアプリとの約束（apitest）

```bash
docker build -t auth:local .
cd apitest
pip install -r requirements.txt
pytest -n 4   # TARGET_IMAGE の既定は auth:local
```

書き方とフィクスチャは [apitest/README.md](../apitest/README.md)。

## 困ったとき

- **ポートが使われている**：`lsof -i :3000`（8080・8054・5493 も）で探して止める
- **Docker のサービスが起動しない**：Docker Desktop が動いているか確かめ、`make docker-up`
- **依存関係のエラー**：`make clean && make setup`
- **ログを見る**：`make docker-logs`、または `docker-compose -f .devcontainer/docker-compose.yml logs postgres`
