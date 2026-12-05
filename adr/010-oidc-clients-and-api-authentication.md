# ADR-010: OIDC、クライアント（システムユーザー）、API の認証必須化

## Status
Proposed

ADR-001 の OIDC エンドポイントのパス（`/v1/auth` など）を置き換える（下の「4. エンドポイント」）。ADR-001 のそれ以外はそのまま有効。

## Context

### 今の認証の流れ（Python 版から引き継いだもの）

```
ブラウザ ── 連携アプリ ──→ 認証アプリ /get-tokens?redirect_uri=https://app/cb
                              └ サインイン済みなら POST /api/tokens {usecase: app のホスト名}
                              └ https://app/cb?refresh_token=<リフレッシュトークン> へ戻す
連携アプリ ── POST /api/tokens/refresh（Bearer リフレッシュトークン）→ アクセストークン
連携アプリのサーバー ── GET /api/users/{id}（認証なし。fastauth の get_user）→ 氏名・メールアドレスなど
```

問題：

1. **リフレッシュトークンを URL で渡している。** ブラウザの履歴、アクセスログ、Referer に残る。一度盗まれると、期限（既定 7 日）まで使える。
2. **連携アプリを登録する仕組みがない。** 戻り先の確認は、環境変数 `ALLOWED_APPLICATION_HOSTS`（ホスト名）だけ。設定しなければ、どのホストにもトークンを渡す。アプリを足すたびにサーバーの設定を変えて再起動する必要がある。
3. **ユーザーと組織の API が、認証なしで読める。** メールアドレス・社員番号・氏名・所属まで取れる。`fastauth` の `get_user`・`get_users`・組織の取得が、この呼び方に依存している。
4. **システムユーザー（アクセスキーでトークンを取る仕組み）は、ほぼ使われていない。** トークンの宛先（`application_urls`）は持つが、何を読めるかの範囲がない。リフレッシュトークンを取り消せない。
5. 標準（OpenID Connect）ではないため、既製のライブラリやフレームワークの OIDC 対応をそのまま使えない。

### 3 つはつながっている

- OIDC のクライアント（連携アプリの登録）は、システムユーザーを広げたものになる。ID・名前・所有者・有効無効・秘密の値（アクセスキー）をすでに持っている。
- API の認証を必須にするには、連携アプリのサーバーがトークンを付けて呼べる必要がある。それがクライアントの client_credentials（今の「アクセスキーでトークンを取る」）。

そのため、3 つを 1 つの設計として決める。

## Decision

### 1. システムユーザーを「クライアント」に広げる

OAuth 2.0 / OIDC のクライアントの台帳にする。今のシステムユーザーは、`client_credentials` だけを使う機密クライアントとしてそのまま残る。

| 項目 | 今 | 足すもの |
| --- | --- | --- |
| ID | `sysuser-…` | そのまま `client_id` にする |
| 秘密の値 | アクセスキー（ハッシュで保存、複数、期限、無効化） | そのまま `client_secret` にする（入れ替えのときに新旧を並べて持てる） |
| 種類 | — | `confidential`（秘密の値を持つ。サーバー側のアプリ）／`public`（持たない。SPA・スマホ。PKCE 必須） |
| 使えるグラント | アクセスキー → トークンのみ | `authorization_code`・`refresh_token`・`client_credentials` から選ぶ |
| 戻り先 | — | `redirect_uris`（完全一致で比べる）、`post_logout_redirect_uris` |
| 読める範囲 | — | `scopes`（下の 3） |
| トークンの宛先 | `application_urls` | そのまま（アクセストークンの `aud`） |

- 戻り先（`redirect_uris`）を登録できるのは管理者だけ。サインイン後にユーザーを送る先になるため。`client_credentials` だけのクライアントは、今と同じく誰でも作れる。
- 画面は、開発者メニューを「連携アプリ（クライアント）」の管理として作り直し、ヘッダーから開けるようにする（今は隠している）。
- テーブルは `system_users` に列を足す（マイグレーションは追加だけ）。

### 2. OIDC（認可コード ＋ PKCE）

```
ブラウザ ── 連携アプリ ──→ 認証アプリ /oauth2/authorize?client_id&redirect_uri&scope=openid…&state&nonce&code_challenge
                              └ 未サインインなら /sign-in?return_to=… に送り、サインイン後に戻る
                              └ https://app/cb?code=<1 回だけ使える短命のコード>&state=… へ戻す
連携アプリ ── POST /oauth2/token（code・code_verifier・クライアント認証）→ ID トークン・アクセストークン・リフレッシュトークン
```

- **認可コード**：1 回だけ使え、期限は 1 分。値はハッシュで保存する。PKCE（S256）は、public クライアントで必須、confidential でも必須にする。
- **同意画面**：社内のアプリだけなので、最初は出さない（クライアントごとの設定で、あとから出せるようにする）。
- **ID トークン**：`sub` はユーザー ID（文字列）。そのほか `aud`（client_id）・`nonce`・`auth_time`・`email`・`email_verified`・`name`・`family_name`・`given_name`。社内の項目（社員番号・PHS 番号・所属・管理者かどうか）は、独自のスコープで要求されたときだけ入れる。
- **リフレッシュトークン**：今の `refresh_sessions` に、クライアントの ID を宛先として保存する（今の「usecase ＝ホスト名」と同じ形）。public クライアントでは、使うたびに入れ替える（rotation）。
- **鍵**：今の RS256 の鍵と JWKS をそのまま使う。
- **ログアウト**：RP-Initiated Logout（`end_session_endpoint`）。戻り先は `post_logout_redirect_uris` に登録したものだけ。

### 3. API の認証を必須にする

`/api` の各エンドポイントは、次のどれかを求める。

| 呼び手 | 渡し方 |
| --- | --- |
| 認証アプリの画面（ブラウザ） | 今の Cookie（`access_token`） |
| 連携アプリ（ユーザーとして） | `Authorization: Bearer <ユーザーのアクセストークン>` |
| 連携アプリのサーバー | `Authorization: Bearer <client_credentials のアクセストークン>`。読める範囲はクライアントの `scopes` |

認証なしで呼べるのは、サインイン・サインアップ・パスワード再設定・ヘルスチェック・JWKS・OIDC のエンドポイントだけにする。

クライアントのスコープ（最初に用意するもの）：`users:read`（ユーザーの一覧・詳細）、`organizations:read`（組織とメンバー）、`sites:read`。

段階的に進める。

1. トークンを付けた呼び出しを受け付ける。認証なしの呼び出しも今までどおり動かし、どのエンドポイントがどこから認証なしで呼ばれているかをログに出す（移行の残りを見つけるため）。
2. 環境変数 `API_AUTH_REQUIRED=true` で、認証なしの呼び出しを 401 にできるようにする。既定は `false`。
3. 2.0.0 で既定を `true` にする。

`fastauth` は新しい版で、クライアントの ID と秘密の値を設定すれば、自動でトークンを取って付けるようにする。

### 4. エンドポイント

画面（SPA）が `/api` 以外のパスを使うため、ADR-001 の `/v1/auth` などは使えない。OIDC のエンドポイントは次のパスに置き、サーバーが画面より先に受け取る。

| エンドポイント | パス |
| --- | --- |
| Discovery | `GET /.well-known/openid-configuration` |
| JWKS | `GET /.well-known/jwks.json`（今の `/api/tokens/jwks` と同じ鍵） |
| Authorization | `GET /oauth2/authorize` |
| Token | `POST /oauth2/token` |
| UserInfo | `GET /oauth2/userinfo` |
| End Session | `GET /oauth2/logout` |

### 5. 実装

- OIDC のプロトコルの部分（パラメータの検証、PKCE、トークンの形、Discovery）は、自分で書かずに、OpenID Certified の Go のライブラリを使う。第一候補は `github.com/zitadel/oidc`（v3。OP 用の `op` パッケージ）。保存先（クライアント・認可コード・セッション）は、そのインターフェースを session と systemuser のコンテキストの infra で実装する。ADR-007 の層の決まりは変えない。
- クライアントは systemuser コンテキスト、認可コード・セッション・トークンは session コンテキストに置く。

### 6. 版の進め方

| 版 | 内容 | 既存のアプリへの影響 |
| --- | --- | --- |
| 1.2.0 | クライアント（1）、スコープと Bearer での API 呼び出し（3 の段階 1・2）、画面の作り直し | なし（足すだけ） |
| 1.3.0 | OIDC（2・4） | なし（足すだけ） |
| — | 連携アプリを順に OIDC と新しい `fastauth`・react-auth に移す | 各アプリの設定変更と再デプロイ |
| 2.0.0 | `/get-tokens` と `/api/tokens`（URL でリフレッシュトークンを渡す流れ）をなくす。`API_AUTH_REQUIRED` の既定を `true` に。Python 版互換の細かい挙動を整理する | 移っていないアプリは動かなくなる |

## 未決事項

1. 連携アプリの数と種類（サーバー側か SPA か）、`fastauth`・react-auth を使っているアプリ。移行の期間と、public クライアントの要否が決まる。
2. 連携アプリのサーバーが、ユーザー・組織の API で何を読む必要があるか。スコープの切り方が決まる。
3. 同意画面が要るアプリ（社外のアプリなど）があるか。
4. 多要素認証・パスキーを入れる予定と時期。ID トークンの `amr`・`acr` の扱いが決まる。
5. ライブラリ（`zitadel/oidc`）の採用。依存が増える代わりに、プロトコルの細部を自分で書かない。

## Consequences

### Positive
- リフレッシュトークンが URL に載らなくなる。戻り先は登録したものだけになる。
- 連携アプリの追加が、サーバーの設定変更ではなく画面での登録になる。
- 個人情報を返す API に認証がかかる。どのアプリが何を読めるかを、スコープで絞れる。
- 標準に沿うので、既製のライブラリやフレームワークの OIDC 対応がそのまま使える。

### Negative
- 連携アプリすべてに、設定変更と再デプロイが要る（2.0.0 まで）。
- 2.0.0 までは、古い流れと新しい流れの両方を保つ。
- 依存ライブラリが増える。
