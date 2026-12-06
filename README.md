# auth
セキュリティ意識の高い会社内で利用可能な、OIDC対応認証アプリケーション。

## 概要
OpenID Connect (OIDC) 1.0仕様に準拠した認証アプリケーションサーバーの要件定義書です。

## 技術スタック

詳細な技術選定理由については以下のADRを参照してください：
- [ADR-003: Frontend Technology Stack](./adr/003-frontend-technology-stack.md)
- [ADR-004: Backend Technology Stack](./adr/004-backend-technology-stack.md)
- [ADR-005: Development Environment Stack](./adr/005-development-environment-stack.md)

これからの計画（OIDC によるシングルサインオン、システムユーザー、API の認証必須化）は [ADR-010](./adr/010-oidc-clients-and-api-authentication.md)。認可をこの認証アプリにまとめる構想は [ADR-011](./adr/011-central-authorization.md)。監査ログ・アプリのログ・マスキングは [ADR-012](./adr/012-audit-log-logging-and-masking.md)。ユーザーの無効化と削除は [ADR-013](./adr/013-user-deactivation-and-deletion.md)。どの版で何を作るかは [docs/roadmap.md](./docs/roadmap.md)。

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

## デプロイ（1 つのコンテナ）

リポジトリ直下の `Dockerfile` が、フロントエンドをビルドして Go のサーバーと 1 つのイメージにまとめる。
サーバーは `/api` 以下を API として、それ以外を画面（`index.html` とビルドしたファイル）として返すので、
ALB などでパスごとにフロントエンドとバックエンドへ振り分ける必要はない。ポートは Python 版と同じ 8000。

```bash
docker build -t auth-go:local .
```

設定は Python 版と同じ環境変数（`DB_PG_*`、`APP_ADMIN_*`、`JWT_ISS` など）。例は [`frontend/e2e/compose.yaml`](./frontend/e2e/compose.yaml)。
コンテナを使わない場合は `make build` で `frontend/dist` と `bin/auth-server` を作り、`FRONTEND_DIR` に `frontend/dist` を指定する。

Python 版からの切り替え（ECR・ECS へのデプロイとデータの移行）は [docs/deployment.md](./docs/deployment.md)。`LEGACY_DATABASE_URL` を設定すると、起動時にデータを移す。

## リリース

Actions の「Release」を `main` で実行し（「Run workflow」でバージョンを指定）、公開する（[`.github/workflows/release.yml`](./.github/workflows/release.yml)）。

1. イメージを 1 回だけビルドする
2. そのイメージで、互換の確認（api-tester・Python 版との比較・本番の 0.0.12 からのデータ移行と切り替え）をする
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
- Python 版（`iteppen/auth-back`・`iteppen/auth-front`）の後継で、API・トークン・ID・環境変数は Python 版と互換。データベースだけは移行が要る（[docs/database](./docs/database/)）。そのため、最初の版は `1.0.0`
- 今の認証の流れを OIDC などに置き換えて、古い API をなくすときに `2.0.0` にする

## 参照仕様
- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [OAuth 2.0 RFC 6749](https://tools.ietf.org/html/rfc6749)
- [JSON Web Token (JWT) RFC 7519](https://tools.ietf.org/html/rfc7519)
- [JSON Web Signature (JWS) RFC 7515](https://tools.ietf.org/html/rfc7515)
## 現行の Python 版からの移行

Go 版は、現行の Python 版（[IT-TEPPEN/authentication](https://github.com/IT-TEPPEN/authentication)）と同じ API を提供することから始める。

- 現行 API の仕様: [docs/api/legacy](./docs/api/legacy/)
- 正解の動き: `authentication` リポジトリの `api-tester`。HTTP だけで外から検証するテスト集で、Go 版にもそのまま流せる
- CI の「Compatibility test (api-tester)」ジョブが、Go 版のイメージで次を確かめる（どれも必須）
  - `api-tester` がすべて通ること
  - [`scripts/compat_diff.py`](./scripts/compat_diff.py) で、公開済みの Python 版と Go 版に同じリクエスト（約 400 件。正しい入力・誤った入力・壊れた本文・ヘッダー・CORS・メールなど）を送り、答えが同じこと。
    違ってよいもの（Python 版の 500 を直したものなど）は [`scripts/compat_known_differences.json`](./scripts/compat_known_differences.json) に理由と一緒に書く。それ以外の違いと、書いてあるのに違わなくなったものは失敗にする
  - Python 版の API で作ったデータを `server import-legacy` で移せること（`scripts/legacy_import_check.py`）
  - `IT-TEPPEN/authentication` は private のため、このリポジトリの Secrets に `AUTHENTICATION_REPO_TOKEN`（`authentication` の Contents を読める fine-grained personal access token）が必要。未登録のあいだは、このジョブは警告を出して省略される

### データベース

Go 版は新しいスキーマを使い、切り替えるときに Python 版のデータベースからデータを移す（`server import-legacy`）。
スキーマの設計、Python 版との対応表、切り替えの手順は [docs/database](./docs/database/) を参照。

### バックエンドの構成

DDD の層（domain・application・infrastructure・interfaces）と、どこで何を確かめるかは [docs/backend-architecture.md](./docs/backend-architecture.md) を参照。

### 実装済みの API と、Python 版との違い

実装済み: `/api/auth`（サインアップ、サインイン、サインアウト、リフレッシュ、ユーザー作成、メール検証、パスワード再設定・変更）、`/api/users`、`/api/organizations`（メンバーを含む）、`/api/sites`、`/api/ogp`、`/api/tokens`（他アプリ用トークンとリフレッシュセッション、JWKS）、`/api/v2`（システムユーザー、アクセスキー、システムユーザー用のトークンと一時トークン）。Python 版（`iteppen/auth-back:0.0.18` と `s-v1` の `auth-api`）の API と設定はすべて移した。
エラーコード、メールの文面、Cookie、アカウントロックの条件などは Python 版と同じにしている。違いは次のとおり。

| 項目 | Python 版 | Go 版 |
| --- | --- | --- |
| パスワードの保存 | salt 付きの SHA-256 | argon2id。移したパスワードはサインインに成功したときに保存し直す |
| トークンや salt の乱数 | 暗号用ではない乱数（`random`） | 暗号用の乱数（`crypto/rand`） |
| 署名鍵の作り直し | 作り直すと古い鍵を消すため、直前に発行したトークンが使えなくなる | 古い鍵も、その鍵で発行したトークンの期限までは検証に使う |
| SMTP の証明書 | 検証しない | 既定では同じく検証しない。`SMTP_TLS_VERIFY=true` で検証する |
| 形式が不正なトークン | 500 になることがある | 401（`UTK201`） |
| 最上位の組織の名前の重複 | 親に関係なく、同じ名前の組織がどこかにあれば追加できない | 最上位どうしでだけ比べる（子組織と同じく、兄弟の中で重複を見る） |
| 子組織がある組織の削除 | 削除済みの子組織も数えるため、子をすべて削除しても親を削除できない。子組織の取得にも削除済みの組織が含まれる | 削除済みの組織は数えず、取得にも含めない |
| 削除済みの組織への割り当て | 割り当てられる | 割当先の組織が存在しないとして 404（`UAU017`） |
| ユーザー情報の二重登録 | データベースのエラーになる | 409（`UUI002`） |
| 形式が正しくない URL でのサイトの追加 | 500 | 400（`url` の項目の誤り） |
| OGP を取得するページの大きさ | 制限なし | 先頭の 2 MiB だけを読む |
| 他アプリへ渡す最初のリフレッシュセッション（5 分） | 期限を確かめず、サーバーの再起動で消えるまでリフレッシュに使える | 5 分を過ぎるとリフレッシュに使えない（`UTK104`）。期限切れのセッションは、どの宛先でもリフレッシュに使えない |
| 他アプリ用トークンの宛先が空 | 空の宛先で発行する | 400（`UTK002`） |
| システムユーザーの名前を、ほかのシステムユーザーの名前に変える | 500 | 409（`USU003`） |
| アプリケーション URL の重複・空 | 作成時は重複したまま保存する。空の URL も保存する | 重複は 1 つにまとめる。空の URL は 400（`application_urls` の項目の誤り） |
| アクセスキーの入力の誤り（名前がない・65 文字以上、期限の単位がない・知らない単位、期限が負） | 500 | 400（項目の誤り）。期限の `0` は、Python 版と同じく期限なし |
| ユーザーのリフレッシュトークンでのシステムユーザー用トークンの再発行 | 500 | 400（`UTK301`） |
| アクセスキーなしで Cookie だけを付けた一時トークンの発行 | 500（応答の形が合わない） | 501（未実装。仕様を決めるまで） |
| 他アプリ用トークンの宛先が空（`ALLOWED_APPLICATION_HOSTS` が未設定のとき） | 空の宛先で発行する | 400（`UTK002`）。設定したときは Python 版も 400 |
| POST の本文が JSON として読めない（壊れた JSON、フォーム形式など） | 500（リクエストを記録する処理が失敗する） | FastAPI と同じ形の 422（`json_invalid` など）。PATCH・DELETE は Python 版も同じ 422 |
| メールアドレスの検証で、コードを送らない（`code` がない・`null`） | 500 | 400（`UAU004`）。失敗の回数には数えない（Python 版も数えない） |
| Cookie のトークンが壊れている（サインイン状態の確認、サインアウト、`/auth/refresh`、Bearer の確認） | 500 | 401（`UTK201`・`UTK102`・`UTK303`）。トークンが壊れていてもサインアウトは成功する（204） |
| 管理者によるユーザー作成で、項目がない | 500 | 400（項目の誤り） |
| パスワードの変更で、項目がない・`null` | 500 | 400（`UAU012`、または項目の誤り） |
| ユーザー情報を登録していないユーザーの更新 | 500 | 404（`UAU013`） |
| メールアドレスの大文字と小文字 | 区別する。`Taro@example.com` と `taro@example.com` で別のアカウントを作れる。サインインも登録したときと同じ大文字小文字が要る | 区別しない（1.1.0）。同じアドレスとして扱い、重複は 409（`UAU002`）。どちらで入力してもサインインでき、連続失敗も合わせて数える。保存するのは入力したままのアドレス |
| 空白だけの姓・名 | 受け付ける（空白の数を文字数として数える） | 前後の空白（全角を含む）を取り除いてから確かめるので、空白だけなら 400（項目の誤り）（1.1.0）。保存するのも取り除いた後の値 |
| ヘルスチェックの文言 | `Health Check O.K. (FastAPI)` | `Health Check O.K. (Go)` |
| `Authorization: Basic `（値が空） | `USU203`（無効なアクセスキー） | `Invalid Authorization header format`。Go の HTTP サーバーが末尾の空白を取り除き、`Basic` だけと区別できないため |
| 失敗した追加でも ID を消費する | 消費する（ID が飛ぶ） | 消費しない。ID の値そのものは API の約束ではない |
| `/` と、`/api` の外の存在しないパス | `/` は `/docs` へ 307、ほかは JSON の 404 | 画面を返す（イメージは画面も配信する。`FRONTEND_DIR` を空にすると Python 版と同じ） |
| 応答の JSON のオブジェクトのキーの順番 | 定義した順 | 名前の順（JSON ではキーの順番に意味はない。誤りの `input` に返す、送られた本文のキーの順番は同じ） |

方針: Python 版が 500 になる場合は、そこまで再現せず、Go 版は適切な 4xx を返す。ヘルスチェックは 200 番台で返ることだけを見ているので、文言は揃えない。

上の表のほかは、Python 版と同じに揃えている。FastAPI・Starlette が API の外側で返すもの（CORS、`/docs`・`/openapi.json`、
存在しないパスの 404、405 と `Allow`、末尾の `/` の転送、本文の読み込みの誤り、500、Cookie の書式）も同じにしている。
確かめ方は、上の「現行の Python 版からの移行」の CI の項（`scripts/compat_diff.py`）を参照。

### 手元で試す

Docker が必要。

```bash
docker build -t auth-go:local .
git clone https://github.com/IT-TEPPEN/authentication.git
cd authentication/api-tester
pip install -r requirements.txt
TARGET_IMAGE=auth-go:local pytest -n 4
```
