# auth

社内で使う認証アプリ。ユーザーのサインインと、システム間連携の認証（システムユーザー）を 1 か所にまとめる。
OpenID Connect によるシングルサインオン、認可、秘密の保管へ広げていく（計画は [docs/roadmap.md](./docs/roadmap.md)）。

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
| バックエンドのコンテキストと、そのつながり | [docs/backend-architecture.md](./docs/backend-architecture.md)（層の決まりは ADR-007） |
| API の一覧・エラーの形・設定（環境変数） | [docs/api](./docs/api/)。サーバーの `/docs`・`/api/v3/openapi.json` でも見られる |
| データベースの設計とマイグレーションの決まり | [docs/database](./docs/database/) |
| 監査ログに残す操作 | [docs/audit-log.md](./docs/audit-log.md) |
| ほかのアプリとの約束を確かめるテスト | [apitest](./apitest/) |
| リリースの手順と版の付け方 | [docs/release.md](./docs/release.md) |
| 本番の版の更新と切り戻し | [docs/upgrade.md](./docs/upgrade.md) |
| 何をどの順番で作るか・進み具合 | [docs/roadmap.md](./docs/roadmap.md) |
| 決めたことと理由 | [adr/](./adr/)（下の一覧） |
| まだ決めていない設計の懸念 | [docs/design-concerns.md](./docs/design-concerns.md) |
| あとで直す小さな課題 | [docs/follow-ups.md](./docs/follow-ups.md) |

### ADR

| # | 内容 | 状態 |
| --- | --- | --- |
| [001](./adr/001-api-versioning-strategy.md) | API のバージョニング（大半は 010・017・018 で置き換え） | Accepted |
| [002](./adr/002-technology-selection-policy.md)〜[005](./adr/005-development-environment-stack.md) | 技術の選び方と、フロントエンド・バックエンド・開発環境の技術 | Accepted |
| [006](./adr/006-backend-development-standards.md) | バックエンドの開発標準（DDD・TDD・コメント） | Accepted |
| [007](./adr/007-backend-package-structure.md) | バックエンドのパッケージ構成とドメインモデルの作り方 | Accepted |
| [008](./adr/008-error-handling.md) | エラーの扱い | Accepted |
| [009](./adr/009-organization-hierarchy-aggregate.md) | 組織体系を 1 つの集約にする | Accepted |
| [010](./adr/010-oidc-clients-and-api-authentication.md) | OIDC、システムユーザー、API の認証必須化（誰が登録・承認するかは 026 で置き換え） | Accepted |
| [011](./adr/011-central-authorization.md) | 認可を認証アプリにまとめる | Proposed |
| [012](./adr/012-audit-log-logging-and-masking.md) | 監査ログ・アプリのログ・マスキング | Accepted |
| [013](./adr/013-user-deactivation-and-deletion.md) | ユーザーの無効化と削除 | Accepted |
| [014](./adr/014-rollback-to-previous-version.md) | 1 つ前の版への切り戻し | Accepted |
| [015](./adr/015-token-grants.md) | 一時トークンの許可 | Accepted |
| [016](./adr/016-secrets-service.md) | 秘密の保管サービス | Accepted |
| [017](./adr/017-compatibility-policy.md) | 互換性の方針（サーバーとライブラリ） | Accepted |
| [018](./adr/018-new-api-shape.md) | 新しい API の置き場所・エラーの形・仕様書（`/api/v3`） | Accepted |
| [019](./adr/019-request-principal.md) | リクエストの利用者（Principal） | Accepted |
| [020](./adr/020-token-formats.md) | トークンの形式（旧形式の凍結と標準形式） | Accepted |
| [021](./adr/021-signing-keys.md) | 署名の鍵の管理 | Accepted |
| [022](./adr/022-groups.md) | グループ | Accepted |
| [023](./adr/023-consistency-boundaries.md) | 強い整合性と弱い整合性の境目 | Accepted |
| [024](./adr/024-system-user-keys.md) | システムユーザーの鍵と、呼び出し元の確かめ方（承認する人は 026 で置き換え） | Accepted |
| [025](./adr/025-api-registration.md) | API の登録（宛先の識別子とスコープ。識別子と登録する人は 026 で置き換え） | Accepted |
| [026](./adr/026-apps-and-approvals.md) | アプリの登録と持ち主、管理者の承認が要る範囲 | Accepted |
| [027](./adr/027-sign-ins.md) | サインイン（認証アプリのサインイン状態）、リフレッシュトークンの入れ替え、`offline_access` | Accepted |
| [028](./adr/028-user-claims.md) | ユーザーの属性とクレーム（ID トークン・userinfo） | Accepted |

ADR を足したら、この表にも足す。後の ADR で決め直したときは、前の ADR の Status と該当箇所に、置き換えた ADR を書く。

## ほかのアプリ向けのライブラリ（`clients/`）

| ライブラリ | パッケージ | 用途 |
| --- | --- | --- |
| [`clients/react-auth`](./clients/react-auth/) | `@teppen/react-auth`（npm） | React の画面。サインインとトークンの取り直し |
| [`clients/fastauth`](./clients/fastauth/) | `teppen-fastauth`（PyPI） | FastAPI の API。トークンの確かめ、システムユーザーのトークンの取得、ユーザーと組織の参照 |
| [`clients/hono-auth`](./clients/hono-auth/) | `@teppen/hono-auth`（npm。まだ公開していない） | Hono のアプリ。サインインと、ほかのアプリから来たトークンの確かめ |
| [`clients/express-auth`](./clients/express-auth/) | `@teppen/express-auth`（npm。まだ公開していない） | Express のアプリ。サインインと、ほかのアプリから来たトークンの確かめ |
| [`clients/nest-auth`](./clients/nest-auth/) | `@teppen/nest-auth`（npm。まだ公開していない） | Nest.js のアプリ。サインインと、ほかのアプリから来たトークンの確かめ |
| [`clients/vue-auth`](./clients/vue-auth/) | `@teppen/vue-auth`（npm。まだ公開していない） | Vue.js の画面。サインインしている人の表示と、サインインへの移動 |
| [`clients/auth-go`](./clients/auth-go/) | `github.com/IT-TEPPEN/auth/clients/auth-go`（Go。まだ公開していない） | Go のアプリ（`net/http`）。サインインと、ほかのアプリの API を呼ぶ・ほかのアプリに API を提供する |
| [`clients/gin-auth`](./clients/gin-auth/) | `github.com/IT-TEPPEN/auth/clients/gin-auth`（Go。まだ公開していない） | `auth-go` を Gin のアプリで使う |
| [`clients/echo-auth`](./clients/echo-auth/) | `github.com/IT-TEPPEN/auth/clients/echo-auth`（Go。まだ公開していない） | `auth-go` を Echo のアプリで使う |
| [`clients/aspnetcore-auth`](./clients/aspnetcore-auth/) | `Teppen.AspNetCore.Auth`（NuGet。まだ公開していない） | ASP.NET Core のアプリ。サインインと、ほかのアプリの API を呼ぶ・ほかのアプリに API を提供する |
| [`clients/secrets-client`](./clients/secrets-client/) | `@teppen/secrets-client`（npm。まだ公開していない） | 秘密の保管サービスから秘密を取り出す（作っている途中） |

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
