# auth

社内で使う認証アプリ。ユーザーのサインインと、システム間連携の認証（システムユーザー）を 1 か所にまとめる。
OpenID Connect によるシングルサインオンと、秘密の保管へ広げていく（計画は [docs/roadmap.md](./docs/roadmap.md)）。

- バックエンド：Go + Gin + PostgreSQL
- フロントエンド：React + TypeScript + Vite + Tailwind CSS（Go のサーバーが SPA として返す）
- ライブラリ：`clients/`（ほかのアプリが認証アプリと連携するためのもの）

使っている版は `backend/go.mod`・`frontend/package.json` を見る。技術を選んだ理由は ADR-002〜005。

## はじめる

```bash
git clone https://github.com/IT-TEPPEN/auth.git
cd auth
# VS Code で開き、「Reopen in Container」を選ぶ
make dev
```

手順・コマンド・テストの流し方は [docs/development-guide.md](./docs/development-guide.md)。

## ドキュメント

| 知りたいこと | 文書 |
| --- | --- |
| 開発環境・コマンド・テスト | [docs/development-guide.md](./docs/development-guide.md) |
| 外とのつながりと、バックエンドのコンテキストの分け方 | [docs/system-overview.md](./docs/system-overview.md)（層の決まりは ADR-007） |
| ほかのアプリとの約束・設定（環境変数） | [docs/api](./docs/api/)。API の一覧は、サーバーの `/docs` と `/api/v3/openapi.json` |
| テーブルを足す・変えるときの決まり | [docs/database](./docs/database/) |
| 監査ログに残す操作 | [docs/audit-log.md](./docs/audit-log.md) |
| ほかのアプリとの約束を確かめるテスト | [apitest](./apitest/) |
| リリースの手順と版の付け方 | [docs/release.md](./docs/release.md) |
| 本番の版の更新と切り戻し | [docs/upgrade.md](./docs/upgrade.md) |
| これから何をどの順番で作るか | [docs/roadmap.md](./docs/roadmap.md) |
| 決めたことと理由 | [adr/](./adr/)（下の一覧） |
| まだ決めていない設計の懸念 | [docs/design-concerns.md](./docs/design-concerns.md) |
| あとで直す小さな課題 | [docs/follow-ups.md](./docs/follow-ups.md) |

### ADR

| # | 内容 |
| --- | --- |
| [002](./adr/002-technology-selection-policy.md)〜[005](./adr/005-development-environment-stack.md) | 技術の選び方と、フロントエンド・バックエンド・開発環境の技術 |
| [006](./adr/006-backend-development-standards.md) | バックエンドの開発の進め方（DDD と TDD） |
| [007](./adr/007-backend-package-structure.md) | バックエンドのパッケージ構成とドメインモデルの作り方 |
| [008](./adr/008-error-handling.md) | エラーの扱い |
| [009](./adr/009-organization-hierarchy-aggregate.md) | 組織体系を 1 つの集約にする |
| [010](./adr/010-oidc-clients-and-api-authentication.md) | OIDC、システムユーザー、API の認証必須化 |
| [011](./adr/011-central-authorization.md) | 認可を認証アプリにまとめる（見送り） |
| [012](./adr/012-audit-log-logging-and-masking.md) | 監査ログ・アプリのログ・マスキング |
| [013](./adr/013-user-deactivation-and-deletion.md) | ユーザーの無効化と削除 |
| [014](./adr/014-rollback-to-previous-version.md) | 1 つ前の版への切り戻し |
| [015](./adr/015-temporary-tokens.md) | 一時トークン |
| [016](./adr/016-secrets-service.md) | 秘密の保管サービス |
| [017](./adr/017-compatibility-policy.md) | 互換性の方針（サーバーとライブラリ） |
| [018](./adr/018-new-api-shape.md) | 新しい API の置き場所・エラーの形・仕様書（`/api/v3`） |
| [019](./adr/019-request-principal.md) | リクエストの利用者（Principal） |
| [020](./adr/020-token-formats.md) | トークンの形式（旧形式の凍結と標準形式） |
| [021](./adr/021-signing-keys.md) | 署名の鍵の管理 |
| [022](./adr/022-groups.md) | グループ |
| [023](./adr/023-consistency-boundaries.md) | 強い整合性と弱い整合性の境目 |
| [024](./adr/024-system-user-keys.md) | システムユーザーの鍵と、呼び出し元の確かめ方 |
| [025](./adr/025-api-registration.md) | API の登録（宛先の識別子とスコープ） |
| [026](./adr/026-apps-and-approvals.md) | アプリの登録と持ち主、管理者の承認が要る範囲 |
| [027](./adr/027-sign-ins.md) | サインイン（認証アプリのサインイン状態）、リフレッシュトークンの入れ替え、`offline_access` |
| [028](./adr/028-user-claims.md) | ユーザーの属性とクレーム（ID トークン・userinfo） |

ADR を足したら、この表にも足す。決め直したときは、前の決定と「置き換えた」という注記を残さず、本文を今の決定に書き直す（経緯は git にある）。すべて置き換わった ADR は消す。番号は使い回さない。

## ほかのアプリ向けのライブラリ（`clients/`）

| ライブラリ | パッケージ | 用途 |
| --- | --- | --- |
| [`clients/react-auth`](./clients/react-auth/) | `@teppen/react-auth`（npm） | React の画面。サインインとトークンの取り直し |
| [`clients/fastauth`](./clients/fastauth/) | `teppen-fastauth`（PyPI） | FastAPI の API。トークンの確かめ、システムユーザーのトークンの取得、ユーザーと組織の参照 |
| [`clients/flask-auth`](./clients/flask-auth/) | `teppen-flask-auth`（PyPI） | Flask と Dash のアプリ。サインインと、ほかのアプリの API を呼ぶ・ほかのアプリに API を提供する |
| [`clients/hono-auth`](./clients/hono-auth/) | `@teppen/hono-auth`（npm） | Hono のアプリ。サインインと、ほかのアプリから来たトークンの確かめ |
| [`clients/express-auth`](./clients/express-auth/) | `@teppen/express-auth`（npm） | Express のアプリ。サインインと、ほかのアプリから来たトークンの確かめ |
| [`clients/nest-auth`](./clients/nest-auth/) | `@teppen/nest-auth`（npm） | Nest.js のアプリ。サインインと、ほかのアプリから来たトークンの確かめ |
| [`clients/vue-auth`](./clients/vue-auth/) | `@teppen/vue-auth`（npm） | Vue.js の画面。サインインしている人の表示と、サインインへの移動 |
| [`clients/auth-go`](./clients/auth-go/) | `github.com/IT-TEPPEN/auth/clients/auth-go`（Go） | Go のアプリ（`net/http`）。サインインと、ほかのアプリの API を呼ぶ・ほかのアプリに API を提供する |
| [`clients/gin-auth`](./clients/gin-auth/) | `github.com/IT-TEPPEN/auth/clients/gin-auth`（Go） | `auth-go` を Gin のアプリで使う |
| [`clients/echo-auth`](./clients/echo-auth/) | `github.com/IT-TEPPEN/auth/clients/echo-auth`（Go） | `auth-go` を Echo のアプリで使う |
| [`clients/aspnetcore-auth`](./clients/aspnetcore-auth/) | `Teppen.AspNetCore.Auth`（NuGet） | ASP.NET Core のアプリ。サインインと、ほかのアプリの API を呼ぶ・ほかのアプリに API を提供する |
| [`clients/secrets-client`](./clients/secrets-client/) | `@teppen/secrets-client`（npm） | 秘密の保管サービスから秘密を取り出す（作っている途中） |

サーバーの変更と同じ PR で直す（ADR-017 の 5）。公開の手順は [docs/release.md](./docs/release.md)。

## デプロイ

リポジトリ直下の `Dockerfile` が、フロントエンドをビルドして Go のサーバーと 1 つのイメージにまとめる。
サーバーは `/api` 以下を API として、それ以外を画面として返すので、ALB などでパスごとに振り分ける必要はない。イメージのポートは 8000。

設定は環境変数（一覧は [docs/api](./docs/api/) の「設定」）。例は [`frontend/e2e/compose.yaml`](./frontend/e2e/compose.yaml)。
コンテナを使わない場合は `make build` で `frontend/dist` と `bin/auth-server` を作り、`FRONTEND_DIR` に `frontend/dist` を指定する。

## 参照仕様

- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [OAuth 2.0 RFC 6749](https://tools.ietf.org/html/rfc6749)
- [JSON Web Token (JWT) RFC 7519](https://tools.ietf.org/html/rfc7519)
- [JSON Web Signature (JWS) RFC 7515](https://tools.ietf.org/html/rfc7515)
