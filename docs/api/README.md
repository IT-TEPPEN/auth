# API の仕様

- OpenAPI: [`backend/internal/platform/httpx/fastapi/openapi.json`](../../backend/internal/platform/httpx/fastapi/openapi.json)。サーバーが `/openapi.json` で返す（`/docs`・`/redoc` も同じ）。今は 1.0 からある API だけが載っている
- 新しい形の API（`/api/v3`。[ADR-018](../../adr/018-new-api-shape.md)）の OpenAPI: [`backend/internal/platform/httpx/v3/openapi.json`](../../backend/internal/platform/httpx/v3/openapi.json)。サーバーが `/api/v3/openapi.json` で返す。手で書き、`go test ./...` がルートと突き合わせる
- 細かい動き（エラーメッセージ、権限、メール送信など）は [`apitest`](../../apitest/)（HTTP だけで外から確かめるテスト）が正解になる

## エンドポイント一覧

「認証」の列は、必要な認証情報を示す。

- **Cookie**: サインイン時に発行される `access_token` と `refresh_token`（HttpOnly）
- **Bearer**: `Authorization: Bearer <トークン>`
- **なし**: 認証不要
- **なし※**: 認証不要。`API_AUTH_REQUIRED=true` のときは Cookie
- **スコープ**: 標準形式のアクセストークン（ADR-020）を `Authorization: Bearer <トークン>` で送る。受け付けるのは、認証アプリ自身の API（`<ISSUER_URL>/api`）を宛先にした、システムユーザーのトークンだけ
  - 標準形式のトークンを送ると、それだけで決まる。正しくなければ、認証不要の API でも 401 で断り、Cookie も見ない。スコープが足りなければ 403（`UTK402`）。どちらも `WWW-Authenticate` を付ける（RFC 6750）
  - 期限切れは 401（`UTK202`）。Cookie の期限切れは 400 のまま
  - 標準形式でない Bearer は、送らなかったのと同じに扱う

### 共通

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/` | なし | 画面（`FRONTEND_DIR` が空なら `/docs` にリダイレクト） |
| GET | `/api/health-check` | なし | ヘルスチェック。`apitest` は起動確認にこれを使う |

### 認証（`/api/auth`）

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| POST | `/api/auth/sign-up` | なし | サインアップ（メールアドレスとパスワード）。Cookie を発行 |
| POST | `/api/auth/sign-in` | なし | サインイン。Cookie を発行。3回連続失敗で警告メール、5回でロック |
| GET | `/api/auth/sign-in` | Cookie | サインイン状態（アクセストークンの中身）を返す |
| DELETE | `/api/auth/sign-in` | Cookie | サインアウト。リフレッシュトークンを無効化 |
| POST | `/api/auth/refresh` | Cookie | トークンを再発行 |
| GET | `/api/auth/sign-in-from-token` | Bearer | Bearer トークンでサインイン状態を確認。ユーザーのトークンだけを受け付ける（1.4.0 までが発行したシステムユーザーのトークンは 401。ADR-020） |
| POST | `/api/auth/users` | Cookie（管理者） | ユーザーを作成し、パスワード設定用のメールを送る |
| POST | `/api/auth/validate-code` | Cookie | メールアドレス検証用の6桁のコードをメールで送る |
| POST | `/api/auth/validate-email` | Cookie | コードでメールアドレスを検証 |
| POST | `/api/auth/reset-password-send-url` | なし | パスワード再設定用のリンクをメールで送る |
| GET | `/api/auth/validate-code` | なし | 再設定コードを確認し、`reset_token` Cookie を発行 |
| POST | `/api/auth/reset-password` | `reset_token` Cookie | パスワードを再設定 |
| PATCH | `/api/auth/password` | Cookie | パスワードを変更 |

### ユーザー（`/api/users`）

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/api/users` | なし※・スコープ `users:read` | ユーザー一覧（`user_id` 複数指定、`email`、`only_before_assign`、`status`（`active`（既定）・`deactivated`・`deleted`）で絞り込み） |
| GET | `/api/users/{id}` | なし※・スコープ `users:read` | ユーザーの詳細。無効・削除したユーザーも返し、状態は `status`（`active`・`deactivated`・`deleted`） |
| POST | `/api/users` | Cookie | サインアップ後のユーザー情報（社員番号・氏名など）の登録 |
| PATCH | `/api/users` | Cookie | 自分のユーザー情報の更新 |
| PATCH | `/api/users/{id}/admin/{is_admin}` | Cookie（管理者） | 管理者権限の付与・解除 |
| PATCH | `/api/users/{id}/active/{is_active}` | Cookie（管理者） | 無効にする（`0`）・有効に戻す（`1`）。それ以外の値は 422。ADR-013。そのユーザーだけが管理する（ほかに有効な管理者のいない）動いているシステムユーザーやグループ、そのユーザーだけが持ち主のアプリ（ADR-026 の 1）があれば、409 で断る（システムユーザーがあれば UAU020、なくてグループがあれば UAU024、アプリだけなら UAU025）。`system_users`（`id`・`app_id`・`name`）と、グループがあれば `groups`（`id`・`name`）、アプリがあれば `apps`（`id`・`name`）を返す。`?force=1` で、それらのシステムユーザーも止める（有効に戻しても、システムユーザーは止まったまま）。グループとアプリは、有効な管理者・持ち主のいないまま残る |
| DELETE | `/api/users/{id}` | Cookie（管理者） | 削除（論理削除。ADR-013）。行と ID は残り、詳細は `status: "deleted"` で返す。メールアドレスと社員番号は空き、同じ人を新しい ID で作り直せる。戻せない。そのユーザーだけが管理する（ほかに有効な管理者のいない）システムユーザー（止まっているものも含む）やグループ、そのユーザーだけが持ち主のアプリがあれば、無効化と同じく 409 で断る。`?force=1` で、それらのシステムユーザーも削除する。ほかのシステムユーザーからは、管理者として外す。すべてのグループと、すべてのアプリの持ち主から外す |

ユーザーと組織の参照 API は、`teppen-fastauth`（[`clients/fastauth`](../../clients/fastauth/)）の 0.3.x までが認証なしで呼んでいる（0.4.0 から、承認されたアプリはトークンを付ける）。
`API_AUTH_REQUIRED=true` にすると、認証なしの呼び出しを 401（`UTK102`）で断り、Cookie かスコープのあるトークンが要る。

### 組織（`/api/organizations`）

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/api/organizations` | なし※・スコープ `organizations:read` | 組織一覧 |
| POST | `/api/organizations` | Cookie（管理者） | 組織を追加 |
| GET | `/api/organizations/{id}` | なし※・スコープ `organizations:read` | 組織の詳細（所属ユーザーを含む） |
| DELETE | `/api/organizations/{id}` | Cookie（管理者） | 組織を削除（子組織があると不可） |
| GET | `/api/organizations/{id}/parents` | なし※・スコープ `organizations:read` | 最上位から自分自身までの組織 |
| GET | `/api/organizations/{id}/children` | なし※・スコープ `organizations:read` | 自分自身と配下のすべての組織 |
| GET | `/api/organizations/{id}/members` | なし※・スコープ `organizations:read` | 所属ユーザーの一覧 |
| POST | `/api/organizations/{id}/members` | Cookie（管理者） | ユーザーを所属させる |
| DELETE | `/api/organizations/{id}/members/{user_id}` | Cookie（管理者） | 所属を解除 |

### サイト・OGP

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/api/sites` | Cookie・スコープ `sites:read` | 連携サイトの一覧 |
| POST | `/api/sites` | Cookie（管理者） | 連携サイトを追加（URL は正規化して保存） |
| DELETE | `/api/sites/{id}` | Cookie（管理者） | 連携サイトを削除 |
| GET | `/api/ogp` | Cookie | 登録済みサイトの OGP を取得（未登録の URL は 400） |

### 他アプリ用トークン（`/api/tokens`）

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| POST | `/api/tokens` | Cookie | 指定した `usecase`（アプリ）向けのトークンを発行。`aud` が `usecase` になる |
| POST | `/api/tokens/refresh` | Bearer | 他アプリ用トークンのリフレッシュ |
| GET | `/api/tokens/my` | Cookie | 自分のリフレッシュセッション一覧 |
| GET | `/api/tokens` | Cookie（管理者） | 全ユーザーのリフレッシュセッション一覧 |
| DELETE | `/api/tokens/my/key/{key_id}` | Cookie | 自分のリフレッシュセッションを削除 |
| GET | `/api/tokens/jwks` | なし | アクセストークン検証用の公開鍵（JWKS、RS256） |

### 監査ログ（`/api/audit-events`。やめる予定）

管理者の画面のための API（1.2.0）。**やめる予定**：同じものを `/api/v3/audit-events` に作り、画面もそちらを使う（ADR-018 の 7）。2.0.0 でなくす。応答には `Deprecation` ヘッダー（RFC 9745）と、移る先を示す `Link: </api/v3/audit-events>; rel="successor-version"` が付き、呼ばれるたびにアプリのログに `"deprecated": true` の行が出る。

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/api/audit-events` | Cookie（管理者） | 一覧。新しい順に 100 件ずつ。次のページは、応答の `next_before_id` を `before_id` に渡す（最後のページでは `null`） |
| GET | `/api/audit-events/export` | Cookie（管理者） | 同じ条件で CSV（UTF-8、BOM 付き）を返す。最大 10,000 件（超えると `UAL004`）。書き出したことを監査ログに残す |

絞り込みのクエリ（どれも省略可）：

| クエリ | 内容 |
| --- | --- |
| `from`・`to` | 期間。RFC 3339（例：`2026-12-01T00:00:00+09:00`）。`from` は含み、`to` は含まない |
| `actor_type`・`actor_id` | 誰が。`actor_type` は `user`・`system_user`・`anonymous`・`system` |
| `action` | 操作。`users:create` のように 1 つ、または `users:` のようにコロンで終えるとそのリソースの操作すべて |
| `target_type`・`target_id` | 何に対して（`users` と ID など） |
| `result` | `success`・`failure`・`denied` |
| `before_id` | ページ送り |

各行には、記録した項目（[監査ログの操作の一覧](../audit-log.md)）に加えて、actor と対象がユーザーなら、そのメールアドレスと氏名（`actor_email`・`actor_name`・`target_email`・`target_name`）が付く。
CSV では、`=`・`+`・`-`・`@` などで始まる値の先頭に `'` を付ける（表計算ソフトが式として実行しないように。ブラウザの種類や、サインインに失敗したときのメールアドレスは誰でも入れられるため）。時刻は日本時間（`+09:00`）。

### 新しい形の API（`/api/v3`）

[ADR-018](../../adr/018-new-api-shape.md) の形で答える。エラーは下の「`/api/v3` のエラーの形」、一覧は `{"items": [...], "next_cursor": ...}`（次のページは `?cursor=<next_cursor>`、最後のページでは `null`）。
エンドポイントの詳しい形は、上の OpenAPI を見る。

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/api/v3/openapi.json` | なし | `/api/v3` の仕様書 |
| GET | `/api/v3/audit-events` | Cookie（管理者） | 監査ログの一覧。絞り込みのクエリは、`/api/audit-events` のものと、`app_id`（アプリに関わる記録。アプリが取ったか断られたトークン、アプリを通ったトークン、アプリ・そのシステムユーザー・API・許可への操作）。ページ送りは `cursor` |
| GET | `/api/v3/audit-events/export` | Cookie（管理者） | 監査ログの CSV。`/api/audit-events/export` と同じ |
| GET | `/api/v3/signing-keys` | Cookie（管理者） | 標準形式の署名の鍵の一覧（ADR-021）。退役・失効した鍵も含め、古い順にすべて返す。項目は `kid`・`purpose`・`state`（`next`・`signing`・`verify_only`・`retired`・`revoked`）・`published_at`・`signing_from`・`signing_until`・`retires_at`・`revoked_at`。秘密鍵と公開鍵は返さない。管理者でなければ `USK001`（403） |
| POST | `/api/v3/signing-keys/{kid}/revoke` | Cookie（管理者） | 鍵を失効させる（漏れたときの操作。ADR-021 の 4）。署名に使っている鍵なら、次の鍵がその場で署名に上がり、新しい次の鍵を作る。答えは操作のあとの鍵の一覧（GET と同じ形）。管理者でなければ `USK002`（403）、知らない kid は `USK004`（404）、退役・失効した鍵は `USK005`（409） |
| POST | `/api/v3/signing-keys/rotate` | Cookie（管理者） | 次の鍵を今すぐ署名に使い、新しい次の鍵を作る。今の鍵は確かめるだけになる（その鍵のトークンは期限まで使える）。答えは操作のあとの鍵の一覧。管理者でなければ `USK003`（403）、次の鍵がなければ `USK006`（409） |
| GET | `/api/v3/apis` | Cookie | API（トークンの受け手）の一覧（ADR-025）。サインインしている人なら誰でも見られる。登録した順に、ページに分けずに返す。項目は `id`・`app_id`（API を持つアプリ。認証アプリ自身の API は `null`）・`identifier`（トークンの `aud`）・`name`・`description`・`scopes`（`name`・`description`・`grant_policy`：許し方。`after_approval` は許してから使う、`on_request` は申し込むと許す）・`built_in`（認証アプリ自身の API。人は変えられない）・`version`・`created_at`・`updated_at` |
| GET | `/api/v3/apis/{id}` | Cookie | API の詳細（一覧と同じ項目）。知らない ID は `UAP001`（404） |
| POST | `/api/v3/apis` | Cookie（アプリの持ち主か管理者） | アプリの API を作る（ADR-026 の 1。1 つのアプリに 1 つ）。本文は `app_id`・`name`・`description`（任意）・`scopes`（任意。`name`・`description`・`grant_policy`。`grant_policy` は `after_approval`・`on_request`・`on_request_by_approved_app`（ADR-026 の 4）。なければ `after_approval`）。識別子は `<ISSUER_URL>/apis/<API の ID>`（ADR-026 の 6）。答えは 201 と作った API（GET と同じ形）、`Location` ヘッダー。入力の誤りは、まとめて先に `UCM001`（400）。知らないアプリは `UCA001`（404）、権限がなければ `UAP002`（403）、アプリにもう API があれば `UAP008`（409） |
| PATCH | `/api/v3/apis/{id}` | Cookie（アプリの持ち主か管理者） | API を変える（ADR-026 の 1）。本文の `version`（読んだときの版）は必須。`name`・`description`・`scopes` は送ったものだけ変え、`scopes` は丸ごと置き換える。`identifier` は送らなくてよく、送るなら今と同じ値。答えは変えたあとの API。入力の誤りは、権限より先にまとめて `UCM001`（400）。権限がなければ `UAP004`（403）、知らない ID は `UAP001`（404）。版が古ければ `UAP005`、識別子が違えば `UAP006`、認証アプリ自身の API は `UAP007`、許可か申し込みのあるスコープを外すと `UAP009`（どれも 409） |
| GET | `/api/v3/apps` | Cookie | アプリの一覧（ADR-026 の 1）。自分が持ち主のアプリを返す。管理者には、すべてのアプリを返す（持ち主のいなくなったアプリを立て直すため）。作った順に、ページに分けずに返す。項目は `id`・`name`・`description`・`url`（アプリの URL。なければ空文字）・`owners`（持ち主のアカウントの ID。小さい順）・`approval`（管理者の承認。`approved_by`・`approved_at`・`key_thumbprint`（鍵の指紋。RFC 7638）・`app_url`（鍵を取ったアプリの URL。持ち主が貼ったものは空文字）・`repository_url`。承認されていなければ `null`。ADR-026 の 8）・`approval_request`（最後の承認の申し込み。`id`・`key_thumbprint`・`app_url`・`repository_url`・`requested_by`・`requested_at`・`expires_at`・`rejected_by`・`rejected_at`。承認されたか、なければ `null`）・`stopped`（管理者が止めた記録。`stopped_by`・`stopped_at`。止めていなければ `null`。ADR-026 の 4）・`version`・`created_at`・`updated_at` |
| GET | `/api/v3/apps/{id}` | Cookie | アプリの詳細（一覧と同じ項目）。持ち主と管理者だけ。ほかの人は `UCA002`（403）、知らない ID は `UCA001`（404） |
| POST | `/api/v3/apps` | Cookie | アプリを作る。サインインしている人なら誰でも作れ、作った人が持ち主になる。本文は `name`・`description`（任意）・`url`（任意。`https://` で始まる 500 文字までの URL で、ユーザー名・クエリ・フラグメントは付けない。末尾の `/` は外して保存する。`ALLOW_HTTP_URLS=true` なら http も）。答えは 201 と作ったアプリ、`Location` ヘッダー。入力の誤りは `UCM001`（400） |
| PATCH | `/api/v3/apps/{id}` | Cookie（持ち主か管理者） | 名前・説明・URL を変える（`url` を空文字にすると、URL を消す）。本文の `version` は必須で、送った項目だけ変える。入力の誤りは、権限より先にまとめて `UCM001`（400）。権限がなければ `UCA003`（403）、知らない ID は `UCA001`（404）、版が古ければ `UCA004`（409） |
| POST | `/api/v3/apps/{id}/owners` | Cookie（持ち主か管理者） | 持ち主を足す。本文は `account_id`。答えは変えたあとのアプリ。権限がなければ `UCA003`（403）、足す人がいないか無効なら `UCA005`（404） |
| DELETE | `/api/v3/apps/{id}/owners/{account_id}` | Cookie（持ち主か管理者） | 持ち主から外す（自分も外せる）。答えは変えたあとのアプリ。権限がなければ `UCA003`（403）、持ち主でなければ `UCA006`（404）、最後の持ち主は `UCA007`、残る持ち主がみな無効なアカウントになるときは `UCA008`（どちらも 409） |
| GET | `/api/v3/apps/{id}/grants` | Cookie（持ち主か管理者） | アプリが使う API のスコープ（許可と申し込み。ADR-026 の 3）。古い申し込みから、ページに分けずに返す。項目は `id`・`app`（使うアプリの `id`・`name`）・`api_id`・`scope`・`mode`（`delegated`：人の代わり、`system_user`：システムユーザー）・`status`（`requested`・`approved`・`rejected`）・`requested_by`・`requested_at`・`decided_by`・`decided_at`（申し込み中は `null`）・`approved_by_policy`（人が決めずに許した許し方。`on_request`・`on_request_by_approved_app`。ほかは `null`）・`in_effect`（アプリが今使えるか。`on_request_by_approved_app` で許したものは、アプリが承認されている間だけ `true`。ADR-026 の 8）。権限がなければ `UAG003`（403）、知らないアプリは `UCA001`（404） |
| POST | `/api/v3/apps/{id}/grants` | Cookie（持ち主か管理者） | API のスコープを使いたいと申し込む。本文は `api_id`・`scope`・`mode`。新しく作れば 201、同じ申し込みがあれば 200（断られたものは出し直し、申し込み中のものはその時の許し方で許せれば許す）。許し方が `on_request` のスコープは申し込むと許され、`on_request_by_approved_app` のスコープは、アプリが承認されていれば申し込むと許される（どちらも `decided_by` は `null`）。答えは許可（一覧と同じ形）。入力の誤りは、権限より先にまとめて `UCM001`（400）。知らないアプリは `UCA001`、知らない API は `UAP001`、API にないスコープは `UAG002`（どれも 404）。権限がなければ `UAG004`（403）。アプリ自身の API は `UAG007`（409） |
| GET | `/api/v3/apis/{id}/grants` | Cookie（API のアプリの持ち主か管理者。認証アプリ自身の API は管理者だけ） | API のスコープを使うアプリの一覧（形はアプリの一覧と同じ）。権限がなければ `UAG003`（403）、知らない API は `UAP001`（404） |
| POST | `/api/v3/grants/{id}/approve`・`/api/v3/grants/{id}/reject` | Cookie（API のアプリの持ち主か管理者。認証アプリ自身の API は管理者だけ） | 申し込みを許す・断る。断ったものも許せる。`on_request_by_approved_app` で許したものを許すと、人が許したものに変わり、アプリの承認に関わらず使える。許したものは断れず `UAG008`（409）。答えは変えたあとの許可。権限がなければ `UAG005`（403）、知らない ID は `UAG001`（404） |
| DELETE | `/api/v3/grants/{id}` | Cookie（許す人か、使うアプリの持ち主） | 許可か申し込みを取り消す（どの状態でも消える）。答えは 204。権限がなければ `UAG006`（403）、知らない ID は `UAG001`（404） |
| GET | `/api/v3/approval-requests` | Cookie（管理者） | 承認の申し込みの一覧（ADR-026 の 8）。管理者が決めるのを待つ申し込みのあるアプリ（期限切れと断ったものは除く）を、古い申し込みから、ページに分けずに返す。項目はアプリの詳細と同じ。管理者でなければ `UAR007`（403） |
| POST | `/api/v3/apps/{id}/approval-requests` | Cookie（持ち主だけ） | アプリの承認を申し込む。認証アプリが、アプリの URL の下の `/auth-setup/jwks.json` から公開鍵を取る（JWK Set。RFC 7517。鍵は 1 つだけ置き、秘密の項目は入れない。転送には従わない。5 秒・64 KB まで）。URL のないアプリは、本文の `public_key` に公開鍵（JWK の JSON）を入れる。鍵は RSA（2048 ビット以上）・P-256・Ed25519。`repository_url` は必須（ソースコードを管理しているリポジトリの URL。http か https で 500 文字まで。ユーザー名は付けない）。管理者が決めるまで 7 日待つ。前の申し込みは置き換える。答えは 200 と変えたあとのアプリ。持ち主でなければ（管理者でも）`UAR006`（403）、その鍵がもう承認されていれば `UAR008`、公開鍵を取れなければ `UAR009`、URL のあるアプリに `public_key` を送れば `UAR010`、取っている間に URL が変われば `UCA004`（どれも 409） |
| POST | `/api/v3/apps/{id}/approval-requests/{request_id}/approve`・`/api/v3/apps/{id}/approval-requests/{request_id}/reject` | Cookie（管理者） | 申し込みの鍵でアプリを承認する（承認済みなら鍵を入れ替える）・断る。`request_id` は読んだ申し込みの ID で、申し込み直しで変わる。答えは 200 と変えたあとのアプリ。その申し込みがもうなければ `UAR001`（404）、断ったものは `UAR003`、期限切れは `UAR004`（どちらも 409）、管理者でなければ `UAR002`（403） |
| GET | `/api/v3/apps/{id}/sso` | Cookie（持ち主か管理者） | アプリの SSO の設定（ADR-010 の 1.1。`OIDC_ENABLED=true` のときだけ）。項目は `client_id`（アプリの ID）・`client_type`（`confidential`：サーバー側のアプリ、`public`：SPA・スマホ）・`redirect_uris`・`post_logout_redirect_uris`・`client_secrets`（`id`・`name`・`active`・`created_by`・`created_at`・`expires_at`。値は返さない）・`version`（client_secret の操作では上がらない）・`created_at`・`updated_at`。ほかの人は `UCA002`（403）、知らないアプリは `UCA001`、SSO の設定がなければ `UCS001`（どちらも 404） |
| POST | `/api/v3/apps/{id}/sso` | Cookie（持ち主か管理者） | SSO の設定を作る（1 つのアプリに 1 つ。管理者の承認は要らない）。本文は `client_type`・`redirect_uris`（1〜10 個）・`post_logout_redirect_uris`（任意。10 個まで）。戻り先は完全一致で比べる URL で、`https://` か `http://` で始め、フラグメントは付けない。confidential のアプリは http の戻り先も使える。public のアプリは https だけ（http は `APP_ENV=development` か `ALLOW_HTTP_URLS=true` のときだけ）で、違えば `UCS005`（400）。答えは 201 と作った設定、`Location` ヘッダー。入力の誤りは、権限より先にまとめて `UCM001`（400）。権限がなければ `UCS002`（403）、もう設定があれば `UCS004`（409） |
| PATCH | `/api/v3/apps/{id}/sso` | Cookie（持ち主か管理者） | SSO の設定を変える。本文の `version` は必須で、送った項目だけ変え、一覧は丸ごと置き換える。種類を public に変えるときは、戻り先も https にする（http が残れば `UCS005`、400）。public に変えると client_secret はすべて消える。入力の誤りは、権限より先にまとめて `UCM001`（400）。権限がなければ `UCS002`（403）、設定がなければ `UCS001`（404）、版が古ければ `UCS003`（409） |
| POST | `/api/v3/apps/{id}/sso/client-secrets` | Cookie（持ち主か管理者） | confidential のアプリの client_secret を発行する（ADR-010 の 1.1）。本文は `name`・`expires_in_days`（1〜730）。答えは 201 と client_secret（GET の `client_secrets` と同じ形）に、値の `value`（`auth_cs_` で始まる。この答えでしか見られない。`Cache-Control: no-store`）。期限の切れていないものは 5 つまで（`UCS008`、409）。public のアプリは `UCS007`（409）。入力の誤りは、権限より先にまとめて `UCM001`（400）。権限がなければ `UCS002`（403）、SSO の設定がなければ `UCS001`（404） |
| PATCH | `/api/v3/apps/{id}/sso/client-secrets/{secret_id}` | Cookie（持ち主か管理者） | client_secret を無効にする・有効に戻す。本文は `active`。答えは変えたあとの client_secret。知らない client_secret は `UCS006`（404） |
| DELETE | `/api/v3/apps/{id}/sso/client-secrets/{secret_id}` | Cookie（持ち主か管理者） | client_secret を消す。答えは 204。知らない client_secret は `UCS006`（404） |
| DELETE | `/api/v3/apps/{id}/approval` | Cookie（管理者） | アプリの承認を外す。鍵も消す。答えは 204。承認されていなければ `UAR005`（409） |
| POST | `/api/v3/apps/{id}/stop`・`/api/v3/apps/{id}/resume` | Cookie（管理者） | アプリを止める・再開する（ADR-026 の 4）。答えは 204。止めている間は、新しいトークンを出さず、認証アプリ自身の API は渡し済みのアクセストークンも断る（ほかのアプリの API は、期限まで受け付けることがある）。リフレッシュトークンは止まり、再開しても使えない。もうその状態なら何も変えない。管理者でなければ `UCA009`（403） |
| GET | `/api/v3/authorization-requests/{id}` | Cookie | 同意画面（ADR-026 の 5）に見せる認可リクエスト。`OIDC_ENABLED=true` のときだけ。項目は `app`（`id`・`name`・`approved`（管理者が承認している）・`owners`）・`scopes`（アプリに渡す、認証アプリ自身の API のスコープ）・`apis`（アプリが本人として使う、ほかのアプリの API。`id`・`name`・`scopes`（`name`・`description`））。期限が切れたか、認可コードを出したか、断ったものは `UAZ001`（404） |
| POST | `/api/v3/authorization-requests/{id}/allow`・`/api/v3/authorization-requests/{id}/refuse` | Cookie | 同意画面で許す・断る。答えは 204。そのあと画面は `/oauth2/authorize/callback?id={id}` に移り、アプリに認可コードか `access_denied` が渡る。開いていない認可リクエストは `UAZ001`（404） |
| GET | `/api/v3/authorized-apps` | Cookie | 自分の代わりに動けるアプリの一覧。`OIDC_ENABLED=true` のときだけ。同意画面で許したアプリと、自分の使えるリフレッシュトークンを持つアプリ。項目は `app`（`id`・`name`・`approved`・`stopped`（管理者が止めている））・`consented`・`scopes`・`apis`（どちらも同意画面と同じ形）・`last_used_at`。最後に使われたものが先 |
| DELETE | `/api/v3/authorized-apps/{id}` | Cookie | 自分の同意を消し、アプリが持つ自分のリフレッシュトークンを止める（ADR-027 の 5）。答えは 204。渡し済みのアクセストークンは期限まで使える。同意も止めるトークンもなければ `UAZ002`（404） |
| GET | `/api/v3/system-users` | Cookie | アプリが持つシステムユーザー（ADR-026）の一覧。サインインしている人なら誰でも見られる。`?app_id=` でアプリを絞る。消したものは返さない。作った順に、ページに分けずに返す |
| GET | `/api/v3/system-users/{id}` | Cookie | システムユーザーの詳細（消したものも `deleted_at` 付きで返す）。知らない ID は `USY001`（404） |
| POST | `/api/v3/system-users` | Cookie（アプリの持ち主） | システムユーザーを作る。本文は `app_id`・`name`。作った人が最初の管理者になる。持ち主でなければ管理者でも `USY003`（403）、承認されていないアプリは `USY004`（409）、名前がアプリの中で重なれば `USY005`（409） |
| PATCH | `/api/v3/system-users/{id}` | Cookie（システムユーザーの管理者か管理者） | 名前を変える・止める・動かす。本文の `version` は必須で、`name`・`is_active` は送ったものだけ変える。古い版は `USY008`（409） |
| DELETE | `/api/v3/system-users/{id}` | Cookie（システムユーザーの管理者か管理者） | 消す（論理削除。名前は空く）。答えは 204 |
| POST | `/api/v3/system-users/{id}/managers` | Cookie（システムユーザーの管理者か管理者） | 管理者を足す。本文は `account_id`。いないか無効なら `USY009`（404） |
| DELETE | `/api/v3/system-users/{id}/managers/{account_id}` | Cookie（システムユーザーの管理者か管理者） | 管理者から外す。最後の管理者は `USY011`（409）、有効な管理者がいなくなるなら `USY012`（409） |

### アプリの鍵の状態（`/oauth2/key-status`）

アプリが、自分の鍵が承認されたかを、サインインせずに聞く（ADR-026 の 8）。何も記録しない。本文は `application/x-www-form-urlencoded` で、`client_id`（アプリの ID）・`client_assertion_type`（`urn:ietf:params:oauth:client-assertion-type:jwt-bearer`）・`client_assertion`（聞きたい鍵で署名した JWT。RFC 7523）を送る。JWT は、公開鍵（秘密の項目なし）を JWS のヘッダーの `jwk` に入れ、`iss`・`sub` がアプリの ID、`aud` が `ISSUER_URL` か呼んだエンドポイントの URL、`exp` が 5 分以内。署名は `RS256`（2048 ビット以上）・`ES256`（P-256）・`EdDSA`（Ed25519）。

答えは 200 と `status`：`approved`（この鍵で承認されている）・`requested`（管理者が決めるのを待っている）・`rejected`（断られた）・`expired`（期限までに決まらなかった）・`unknown`（この鍵の申し込みも承認もない。承認を外した・別の鍵に入れ替えた・申し込みが置き換わったか取り消されたときを含む）。

エラーは RFC 6749 の 5.2 の形（`{"error": ..., "error_description": ...}`。説明は英語）で、Problem Details ではない。知らないアプリか、署名を確かめられなければ `invalid_client`（401）、項目が足りなければ `invalid_request`（400）。

### システムユーザーのトークン（`/oauth2/token`）

承認されたアプリが、自分のシステムユーザーとして、ほかのアプリの API を呼ぶためのトークンを取る（ADR-026 の 8。RFC 7523 の JWT Bearer）。`OIDC_ENABLED` に関係なく使える。`POST /oauth2/token` に、次を `application/x-www-form-urlencoded` の本文で送る。

| 項目 | 内容 |
| --- | --- |
| `grant_type` | `urn:ietf:params:oauth:grant-type:jwt-bearer` |
| `assertion` | 承認された鍵で署名した JWT。`iss` がアプリの ID、`sub` がシステムユーザーの ID、`aud` が `ISSUER_URL` か `<ISSUER_URL>/oauth2/token`、`exp` が 5 分以内。署名の種類は、上の `client_assertion` と同じ |
| `resource` | 呼びたい API の識別子（RFC 8707）。1 つだけ。トークンの `aud` になる |
| `scope` | 使うスコープ（空白で区切る）。省くと、システムユーザーに割り当てられ、今使えるスコープのすべて |

答えは `access_token`・`token_type`（`Bearer`）・`expires_in`（秒。`ACCESS_TOKEN_LIMIT` と 60 分の短いほう）・`scope`。リフレッシュトークンは返さない（期限が切れたら、もう一度取る）。トークンは標準形式（ADR-020 の 3）で、受け手は `/.well-known/jwks.json` の鍵で確かめる。発行したあとは取り消せず、割り当てや承認を外しても、期限までは使える。

エラーは RFC 6749 の 5.2 の形（説明は英語）。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_request` | 400 | 項目が足りない・2 つ以上ある |
| `invalid_grant` | 400 | `assertion` を確かめられない（署名・期限・宛先が違う、アプリが承認されていない）。`sub` が、そのアプリのシステムユーザーでない・止めてある・消してある |
| `invalid_target` | 400 | `resource` がない・2 つ以上ある・知らない API |
| `invalid_scope` | 400 | 割り当てられていないか、許可が止まっているスコープがある。`scope` を省いたときは、その API で使えるスコープが 1 つもない |
| `unsupported_grant_type` | 400 | ほかの `grant_type` |
| `server_error` | 500 | 署名の鍵がない（`KMS_KEY_ID` を設定していない、KMS に届かないなど） |

### 一時トークン（`/oauth2/token` の `authorization_details`）

承認されたアプリが、できることと使ってよい場所を絞ったトークンを取り、ほかのもの（AI エージェントなど）に渡す（ADR-015）。`TOKEN_GRANTS_ENABLED=true` のときだけ。上の「システムユーザーのトークン」に、次を足して送る。

| 項目 | 内容 |
| --- | --- |
| `authorization_details` | できること。1 つ以上のオブジェクトの JSON の配列（RFC 9396） |
| `expires_in` | 期限（秒。1〜3600）。省くと、システムユーザーのトークンと同じ |

どのオブジェクトにも、次の 2 つを書く。ほかの項目は、受け手の API が決める。認証アプリは中身を見ず、そのまま監査ログに残し、受け手に渡す。秘密は書かない。

| 項目 | 内容 |
| --- | --- |
| `type` | `resource` と同じ、受け手の API の識別子 |
| `source_networks` | トークンを使ってよい場所。CIDR の配列（1 つ以上）。`/8` より広い範囲は断る |

```json
[{
  "type": "https://auth.example/apis/api-Ab12Cd34",
  "source_networks": ["10.20.0.0/16"],
  "project": "team/app",
  "issues": [12],
  "actions": ["read", "comment"]
}]
```

- `scope` は付けない。システムユーザーは、受け手の API のスコープを 1 つ以上使えなければならない。
- 答えは `access_token`・`token_type`・`expires_in`・`authorization_details`。`scope` はない。
- **できることも、スコープも、トークンには入っていない。** 一時トークンに対応していない API は、スコープが足りないトークンとして断る。受け手が中身を聞く口は、まだない（[roadmap](../roadmap.md) の E2）。

エラーは、システムユーザーのトークンと同じものに、次を足す。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_authorization_details` | 400 | 上の形でない。`TOKEN_GRANTS_ENABLED` が `false` |
| `invalid_request` | 400 | `expires_in` が 1〜3600 でない |
| `invalid_scope` | 400 | `scope` を付けた |

### ほかのアプリの API を頼む（`/oauth2/authorize` の `resource`）

アプリが、サインインした人としてほかのアプリの API を呼びたいときは、認可リクエストに、使いたい API の識別子を `resource`（RFC 8707）で付ける（ADR-010 の 2.1）。`OIDC_ENABLED=true` のときだけ。先に、アプリの画面で、API のスコープを「人の代わり」（`delegated`）で申し込んでおく。

- `resource` は、API ごとに 1 つずつ、20 個まで付けられる。
- `scope` は、頼んだ API すべてに当たる。API ごとに分けては頼めない。
- API の持ち主が許していないスコープは、黙って外す。
- `openid`・`profile`・`email`・`offline_access` は、`resource` に関係なく認証アプリのもの。
- `resource` を付けたときに、認証アプリの API のスコープ（`users:read` など）も使うなら、認証アプリの API の識別子（`<ISSUER_URL>/api`）も `resource` に入れる。

例：経費の API は `items:read` と `items:write` を、在庫の API は `items:read` だけを、アプリに許している。

```
scope=openid items:read items:write
resource=<ISSUER_URL>/apis/api-経費の ID
resource=<ISSUER_URL>/apis/api-在庫の ID
```

| API | 渡るスコープ |
| --- | --- |
| 認証アプリ | `openid` |
| 経費 | `items:read`・`items:write` |
| 在庫 | `items:read` |

同意画面には、API ごとに、API の持ち主が付けた説明を見せる。頼む API を足すと、同意画面をもう一度出す（承認したアプリには出さない）。

知らない API の `resource` か、20 個を超えるときは、`redirect_uri` に `invalid_target` を返す。

認可コードと交換するアクセストークンは、今までどおり認証アプリの API 宛て。ほかの API 宛てのトークンは、それを交換して取る（下の「アクセストークンの交換」）。認可コードの交換やリフレッシュにほかの API の `resource` を付けると、`invalid_target` で断る。

**ライブラリのない言語のアプリへ**：`clients/` のライブラリは次のことをする。自分で書くときも、同じようにする。

1. サインインのときに、使う API すべての `resource` と `scope` をまとめて送る。
2. 受け取ったトークンは、アプリのサーバーだけに置く。ブラウザに渡さない。
3. API を呼ぶ前に、アクセストークンを、その API 宛てのトークンに交換する。5 分ほど使い回し、そのあとは交換し直す。長く使い回すほど、取り消しが効くのが遅れる。
4. 交換が `invalid_request` で断られたら、リフレッシュしてもう一度だけ交換する。リフレッシュが `invalid_grant` なら、サインインは終わっている。
5. リフレッシュトークンは、同時に 2 回使わない（下の「リフレッシュ」）。`scope` は付けない。付けると、外されたスコープがあるときに `invalid_scope` になる。
6. 使う API を増やしたら、サインイン済みの人にも、もう一度サインインしてもらう。

**API を持つアプリへ**：別々の API が、同じ名前のスコープを持つことがある。トークンを受け取ったら、スコープだけでなく、`aud` が自分の API の識別子であることも必ず確かめる。

### 認可コードの交換（`/oauth2/token`）

アプリが、`/oauth2/authorize` で受け取った認可コードを、サインインした人の ID トークンとアクセストークンに換える（ADR-010 の 2。OIDC Core の Authorization Code Flow）。`OIDC_ENABLED=true` のときだけ。`POST /oauth2/token` に、次を `application/x-www-form-urlencoded` の本文で送る。

| 項目 | 内容 |
| --- | --- |
| `grant_type` | `authorization_code` |
| `code` | 受け取った認可コード。1 回だけ、1 分以内に使える |
| `redirect_uri` | 認可リクエストと同じ値 |
| `code_verifier` | PKCE の値（RFC 7636）。認可リクエストの `code_challenge` のもと |
| `client_id`・`client_secret` | confidential のアプリは `client_secret` を、Authorization ヘッダー（`client_secret_basic`）か本文（`client_secret_post`）で送る。public のアプリは `client_id` だけを本文で送る |

答えは `access_token`・`token_type`（`Bearer`）・`expires_in`（秒）・`scope`・`id_token`・`refresh_token`。

- ID トークンの `aud` はアプリの `client_id`。中身は ADR-028 の 1。
- アクセストークンは標準形式（ADR-020 の 3）で、`aud` は認証アプリ自身の API（`<ISSUER_URL>/api`）。userinfo と、アプリに許された認証アプリの API のスコープに使う。

エラーは RFC 6749 の 5.2 の形（説明は英語）。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_request` | 400 | 項目が足りない・2 つ以上ある |
| `invalid_client` | 401 | `client_id` のアプリが SSO を使えない、`client_secret` が違う・無効・期限切れ、confidential なのに送らない、public なのに送った。Authorization ヘッダーで送ったときは `WWW-Authenticate` が付く |
| `invalid_grant` | 400 | 認可コードが違う・期限切れ・一度使った・ほかのアプリのもの、`redirect_uri` が違う、`code_verifier` が合わない、本人がそのあとサインアウトした。一度使ったコードが送られたときは、そのコードから出したリフレッシュトークンも止める |
| `invalid_target` | 400 | ほかのアプリの API の `resource` を付けた。`code` は使ったことにならない |
| `unsupported_grant_type` | 400 | `OIDC_ENABLED=false` のとき |
| `server_error` | 500 | 署名の鍵がない |

### リフレッシュ（`/oauth2/token`）

アプリが、リフレッシュトークンを、新しいトークンに換える（ADR-027 の 7）。`OIDC_ENABLED=true` のときだけ。`POST /oauth2/token` に、次を送る。

| 項目 | 内容 |
| --- | --- |
| `grant_type` | `refresh_token` |
| `refresh_token` | 前の答えの `refresh_token` |
| `scope` | 省略できる。送ると、もとのスコープの一部だけに狭める（RFC 6749 の 6） |
| `client_id`・`client_secret` | 認可コードの交換と同じ |

答えは認可コードの交換と同じ形で、`refresh_token` は新しい値になる。

- 使うたびに新しいリフレッシュトークンを返す。前のトークンは、30 秒だけ受け付ける。ほぼ同時のリフレッシュを止めないためで、アプリは新しいほうを使う。
- 30 秒を過ぎた前のトークンが送られてきたら、そのサインインから出たリフレッシュトークンを、どのアプリの分もすべて止める（盗まれた疑い）。本人は、アプリからサインインし直す。
- 使える間は、サインインも延びる（ADR-027 の 2）。サインインが終わる（期限切れ・サインアウト）と、使えなくなる。
- `offline_access` を許されたリフレッシュトークンは別（ADR-027 の 6）：サインインが終わっても使え、サインインも延ばさない。最後に使ってから 90 日、同意画面で許してから 1 年で使えなくなる。
  - `offline_access` を頼めるのは、管理者が承認したアプリだけ。ほかのアプリが頼んでも、黙って外す。
  - 承認したアプリでも、本人が許していないか、許してから 1 年たっていれば、`/oauth2/authorize` は同意画面を出す。
- ID トークンに `nonce` は入らない。`auth_time` は、サインインしたときのまま。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_request` | 400 | 項目が足りない・2 つ以上ある |
| `invalid_client` | 401 | 認可コードの交換と同じ |
| `invalid_grant` | 400 | リフレッシュトークンが違う・止められた・ほかのアプリのもの、サインインが終わった（`offline_access` は 90 日使わなかった、許してから 1 年たった）、本人が無効になった、アプリがもう本人をサインインさせられない（管理者の承認を取り消し、本人も同意していない）、入れ替えてから 30 秒を過ぎたトークンが送られた |
| `invalid_scope` | 400 | もとのスコープにないスコープを送った |
| `invalid_target` | 400 | ほかのアプリの API の `resource` を付けた。`refresh_token` は使ったことにならない |
| `unsupported_grant_type` | 400 | `OIDC_ENABLED=false` のとき |

### アクセストークンの交換（`/oauth2/token`）

アプリが、サインインで受け取ったアクセストークンを、ほかのアプリの API 宛てのトークンに換え、サインインした人としてその API を呼ぶ（ADR-010 の 2.1。RFC 8693 の Token Exchange）。`OIDC_ENABLED=true` で、`client_secret` を持つアプリ（confidential）だけ。先に、サインインのときに `resource` でその API を頼んでおく。`POST /oauth2/token` に、次を `application/x-www-form-urlencoded` の本文で送る。

| 項目 | 内容 |
| --- | --- |
| `grant_type` | `urn:ietf:params:oauth:grant-type:token-exchange` |
| `subject_token` | 認可コードの交換かリフレッシュで受け取った、期限内のアクセストークン |
| `subject_token_type` | `urn:ietf:params:oauth:token-type:access_token` |
| `resource` | 呼びたい API の識別子。1 つだけ。トークンの `aud` になる |
| `scope` | 使うスコープ（空白で区切る）。省くと、その API で使えるスコープのすべて |
| `requested_token_type` | 省略できる。送るなら `subject_token_type` と同じ値 |
| `client_id`・`client_secret` | 認可コードの交換と同じ |

答えは `access_token`・`issued_token_type`・`token_type`（`Bearer`）・`expires_in`（秒）・`scope`。リフレッシュトークンは返さない。

- API ごとに 1 つずつ取る。何度でも、同時にも交換でき、元のトークンは変わらない。期限が切れたら、もう一度交換する。
- 渡るのは、本人が許し、API の持ち主が今も許しているスコープだけ。リフレッシュで `scope` を狭めたら、そのトークンで交換できる範囲も狭くなる。
- サインアウトや取り消しのあとは交換できない。渡し済みのトークンは、期限まで使える。
- `actor_token` と `audience` には対応しない。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_request` | 400 | 項目が足りない・2 つ以上ある・対応しない項目がある。`subject_token` が違う・期限切れ・ほかのアプリのもの、サインインが終わった、本人が無効になった、アプリがもう本人をサインインさせられない。リフレッシュし直せば続けられることがある |
| `invalid_client` | 401 | 認可コードの交換と同じ |
| `unauthorized_client` | 400 | public のアプリ |
| `invalid_target` | 400 | `resource` がない・2 つ以上ある・知らない API・サインインのときに頼んでいない API・今は許されていない API |
| `invalid_scope` | 400 | その API で許されていないスコープを送った |
| `unsupported_grant_type` | 400 | `OIDC_ENABLED=false` のとき |

#### 受け取ったトークンの交換

人の代わりに呼ばれたアプリが、受け取ったトークンを次のアプリの API 宛てに換え、同じ人としてその API を呼ぶ（例：勤怠 → 経費 → 会計の、経費）。管理者が承認したアプリ（ADR-026 の 8）だけ。項目は上と同じで、次だけが違う。

| 項目 | 内容 |
| --- | --- |
| `subject_token` | 自分の API が受け取った、期限内のアクセストークン |
| `client_assertion_type` | `urn:ietf:params:oauth:client-assertion-type:jwt-bearer` |
| `client_assertion` | 承認された鍵で署名した JWT。`iss` と `sub` がアプリの ID、ほかは「システムユーザーのトークン」の `assertion` と同じ |
| `client_id` | 省略できる。`client_secret` は送らない |

- 渡るのは、次の API の持ち主が、このアプリに「人の代わり」で許しているスコープ。本人の同意は求めない。認証アプリ自身の API 宛てには換えられない。
- トークンの `sub` は本人、`client_id` はこのアプリ。`act` に、このアプリから、本人がサインインしたアプリまでを順に入れる。例：`{"sub": "<経費>", "act": {"sub": "<勤怠>"}}`。受け手が許すかを決めるのに使ってよいのは、いちばん外側だけ（RFC 8693 の 4.1）。
- 期限は、受け取ったトークンの期限を超えない。
- 本人がサインアウトする、勤怠への許可を取り消す、途中のアプリの承認が外れるか止められると、換えられない。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_client` | 401 | `client_assertion` を確かめられない。アプリが承認されていないか、止められている |
| `invalid_request` | 400 | `subject_token` が違う・期限切れ・このアプリの API 宛てではない・人の代わりのものではない。もとのサインインが続いていない。通ったアプリが 5 つを超える |
| `invalid_target` | 400 | `resource` がない・2 つ以上ある・知らない API・このアプリに「人の代わり」で許されていない API |
| `invalid_scope` | 400 | その API で許されていないスコープを送った |

### ユーザー情報（`/oauth2/userinfo`）

アプリが、サインインした人の今の情報を、アクセストークンで読む（OIDC Core の 5.3）。`OIDC_ENABLED=true` のときだけ。`GET` か `POST` で、アクセストークンは `Authorization: Bearer` で送る（`POST` は本文の `access_token` でもよい）。

答えは、トークンのスコープに応じたクレームの JSON（ADR-028 の 2）。聞かれるたびに、今の値を返す。

- 値のないクレームは入れない（プロフィールのない人の `profile` の項目、PHS 番号のない人の `phs_number`）。組織のない人の `organizations` は `[]`。
- アクセストークンは取り消せないので、サインインが終わっても、期限（最長 60 分）までは答える。本人が無効になったら答えない。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_request` | 401 | アクセストークンがない |
| `invalid_token` | 401 | トークンが違う・期限切れ・人のものでない（システムユーザー）、本人が無効になったか、もういない |
| `insufficient_scope` | 403 | トークンのスコープに `openid` がない（リフレッシュで外した） |

401 と 403 には `WWW-Authenticate`（RFC 6750 の 3）を付ける。

### サインアウト（`/oauth2/logout`）

アプリが、ブラウザーをここに送って、本人をサインアウトさせる（RP-Initiated Logout 1.0）。`OIDC_ENABLED=true` のときだけ。`GET` だけ（サインインの Cookie は `SameSite=Lax` で、リンクで来たときだけ届くため）。

| 項目 | 内容 |
| --- | --- |
| `id_token_hint` | 必須。その人のサインインでアプリが受け取った ID トークン。期限が切れていてもよい |
| `client_id` | 省略できる。送るなら、ID トークンのアプリと同じ |
| `post_logout_redirect_uri` | 省略できる。SSO の設定の `post_logout_redirect_uris` のどれかと完全に一致するもの。省くと、認証アプリの画面に戻す |
| `state` | 省略できる。戻り先に、そのまま付けて返す |

- ブラウザーのサインインが ID トークンの本人のものなら、画面のサインアウトと同じく、サインインと画面のセッションを止め、Cookie を消す（ADR-027 の 3・5）。`offline_access` のないリフレッシュトークンは使えなくなる。
- ほかの人の ID トークンなら、誰もサインアウトさせずに、戻り先に戻す。
- 断るときは、戻り先に戻さず、`invalid_request`（400）のエラーを返す：`id_token_hint` がない・正しくない（認証アプリが出した ID トークンでない、`client_id` が違う、アプリがもうない）、`post_logout_redirect_uri` が登録されていない。
- アプリが自分で持っているサインイン状態は、アプリが消す。

## エラーの形

`/api/v3` 以外は、FastAPI の形に合わせる。

```json
// 業務エラー（400 / 401 / 403 / 404 / 409）: 先頭にエラーコードが付く
{"detail": "[UTK102] トークンがありません。"}

// 入力チェックのエラー（400）
{"detail": [{"msg": "1文字以上で入力してください。", "name": "username", "type": "string_too_short"}]}

// クエリパラメータの欠落など（422）: FastAPI 標準の形
{"detail": [{"loc": ["query", "url"], "type": "missing", "msg": "Field required", "input": null}]}
```

### `/api/v3` のエラーの形

RFC 9457 の `application/problem+json`（ADR-018 の 3）。401・404・405・500 も同じ形。呼ぶ側は `code` で分岐する（`detail` の文章は変わることがある）。

```json
// 業務エラー: code は上の形の [コード] と同じ一覧
{"type": "about:blank", "title": "Forbidden", "status": 403, "code": "UAL001",
 "detail": "監査ログの閲覧が許可されていません。", "request_id": "4f1c…"}

// 入力の誤り（400）: 形の誤りも値の誤りも、すべての項目をまとめて返す
{"type": "about:blank", "title": "Bad Request", "status": 400, "code": "UCM001", "detail": "入力に誤りがあります。",
 "request_id": "4f1c…",
 "errors": [{"in": "query", "field": "from", "code": "invalid_format", "message": "日時は RFC 3339（例：2026-12-01T00:00:00+09:00）で指定してください。"}]}
```

| `code` | ステータス | いつ |
| --- | --- | --- |
| `UCM001` | 400 | 入力の誤り（`errors` に項目ごと） |
| `UCM002` | 404 | `/api/v3` の下に、そのパスがない |
| `UCM003` | 405 | そのメソッドがない（`Allow` ヘッダーに使えるメソッド） |
| `UCM004` | 500 | サーバーの中の失敗 |
| そのほか | | 各 API のエラーコード（`UTK102`・`UAL001` など） |

## 設定（環境変数）

`apitest` は、次の環境変数を渡して API のコンテナを起動する
（`apitest/support/stack.py` の `api_env()`）。Go 版も同じ名前で受け取る。

| 環境変数 | 例 | 用途 |
| --- | --- | --- |
| `APP_ADMIN_EMAIL` / `APP_ADMIN_PASSWORD` | `admin@example.com` | 起動時に作る管理者 |
| `ADMIN_MAILING_LIST` | `admin@example.com` | メール本文に載せる問い合わせ先 |
| `DB_PG_USER` / `DB_PG_PASSWORD` / `DB_PG_HOST` / `DB_PG_NAME` | `user` / `password` / `db` / `testdb` | PostgreSQL の接続先 |
| `ACCESS_TOKEN_LIMIT` | `60` | アクセストークンの有効期限（分）。60 より大きくしても、標準形式のトークンは 60 分 |
| `REFRESH_TOKEN_LIMIT` | `3600` | リフレッシュトークンの有効期限（分） |
| `SECRET_KEY_LIFESPAN` | `3600` | 署名鍵を作り直す間隔（分） |
| `JWT_ALGORITHM` | `RS256` | 署名方式 |
| `JWT_ISS` | `http://api-app:8000` | トークンの `iss` |
| `ISSUER_URL` | `https://auth.example.com` | 標準形式のトークンの `iss` と、API の識別子のもと（必須。詳しくは下） |
| `MAIL_FROM` | `no-reply@example.com` | 送信元メールアドレス |
| `SMTP_HOST` / `SMTP_PORT` | `mail` / `1025` | SMTP サーバー（STARTTLS を使う） |
| `AP_HOST` | `auth.example.com` | メール本文のリンクのホスト名 |
| `APP_NAME` | `共通認証アプリ`（既定値） | メールの件名の先頭に付けるアプリ名 |
| `ALLOWED_APPLICATION_HOSTS` | `app1,app2` | 他アプリ用トークン（`POST /api/tokens`）を発行してよいアプリ（カンマ区切り、大文字小文字は区別しない）。未設定ならすべて |
| `CORS_ALLOWED_ORIGINS` | `https://auth.example.com,https://app1.example.com` | API を呼び出してよいブラウザのオリジン（カンマ区切り、末尾の `/` は除く）。未設定ならすべて（`docs/design-concerns.md` の 9） |

API は **ポート 8000** で待ち受ける。

Go 版だけの設定:
- `SMTP_TLS_VERIFY=true` で、STARTTLS のときに SMTP サーバーの証明書を検証する（既定では検証しない）。
- `APP_ENV` は `production`（既定）か `development`。それ以外の値では起動しない。`development` は、本番で使ってはいけない設定（http の issuer〔ADR-020〕、KMS の代わりの手元の鍵など）を許す。開発コンテナは `development`。本番と、本番に近い確かめ（`apitest`・画面の E2E）は設定しない（`production`）。
- `ISSUER_URL` は、標準形式のトークン（ADR-020）と OIDC の `iss`。https の URL で、クエリ・フラグメント・末尾の `/` は付けない（例：`https://auth.example.internal`）。http は `APP_ENV=development` か `ALLOW_HTTP_URLS=true` のときだけ。必須で、未設定か条件に合わない値では起動しない。API の識別子は、ここから組み立てる（`<ISSUER_URL>/api`・`<ISSUER_URL>/apis/<API の ID>`。ADR-025・026）。旧形式の `iss`（`JWT_ISS`）とは別で、今のトークンには影響しない。
- `ALLOW_HTTP_URLS=true` で、本番でも `ISSUER_URL` と、そこから組み立てる API の識別子（ADR-026 の 6）・アプリの URL（ADR-026 の 8）に http の URL を許す（既定は https だけ）。http で動かしている社内のネットワーク向け。`ISSUER_URL` を http にすると、受け手が署名の公開鍵（JWKS）を http で取るので、途中で鍵をすり替えられないネットワークでだけ使う。OIDC のライブラリには、http の issuer を断るものがある。
- `LOCAL_KMS_KEY` は、開発とテスト用の暗号の鍵（32 バイトを base64 で。例：`openssl rand -base64 32`）。署名の鍵や秘密を DB に暗号化して置くときに、KMS の代わりに使う（ADR-021 の 5）。鍵が暗号文と同じところに置かれるので、`APP_ENV=development` のときだけ使える。本番で設定すると起動しない。開発コンテナには設定してある。設定すると、`KMS_KEY_ID` と同じく署名の鍵を用意する。開発では、秘密の保管サービスの鍵（`SECRETS_KMS_KEY_ID` の代わり）にも使う。
- `KMS_KEY_ID` は、本番で標準形式の署名の鍵（ADR-021）を暗号化するための AWS KMS の鍵（鍵の ID・ARN・エイリアス。例：`alias/auth`）。リージョンと資格情報は AWS の既定（ECS では `AWS_REGION` とタスクロール）を使う。タスクロールには、この鍵への `kms:GenerateDataKey` と `kms:Decrypt` だけを許す（ADR-021 の 5）。`LOCAL_KMS_KEY` と一緒には設定できない。設定すると、起動時と 1 分ごとに標準形式の署名の鍵を確かめ、足りなければ作る（ADR-021 の 3。最初の起動で 2 本）。KMS に届かないなどで用意できないときは、エラーのログを出して起動する（旧形式のトークンと画面は、この鍵を使わない）。設定しないと、システムユーザーのトークン（`POST /oauth2/token`）は取れず、`server_error`（500）を返す。秘密の保管サービス（ADR-016）は、これとは別の鍵（`SECRETS_KMS_KEY_ID`）を使う。
- `API_AUTH_REQUIRED=true` で、認証なしで読めた API（ユーザーと組織の参照）を、認証なしなら断る（ADR-010 の 3）。既定は `false`。入れる前に、リクエストのログの `credentials` で、認証なしで呼ぶアプリがなくなったのを確かめる（探し方は [upgrade](../upgrade.md)）。
- `SECRETS_ENABLED=true` で、秘密の保管サービスとグループ（ADR-016・022）を使えるようにする。既定は `false`。作っている途中なので、設定しない。
- `TOKEN_GRANTS_ENABLED=true` で、一時トークン（ADR-015）を発行できるようにする。既定は `false`。作っている途中なので、設定しない。
- `SECRETS_KMS_KEY_ID` は、秘密の保管サービスの秘密を暗号化する AWS KMS の鍵（形は `KMS_KEY_ID` と同じ）。署名の鍵とは別の鍵にする（同じ値では起動しない）。秘密用の鍵だけを無効にすれば、サインインとトークンの発行を止めずに、秘密の取り出しだけを止められる（ADR-016 の 3）。`SECRETS_ENABLED=true` のときは必須（`APP_ENV=development` では、代わりに `LOCAL_KMS_KEY` でもよい）。`LOCAL_KMS_KEY` と一緒には設定できない。
- `OIDC_PKCE_OPTIONAL_CLIENTS` は、PKCE を付けなくてよいアプリの `client_id`（カンマ区切り）。OpenID の適合性テストのためのもので（ADR-010 の 2）、confidential のアプリにだけ効く。`APP_ENV=development` 以外で設定すると起動しない。
- `LOG_FORMAT` でログの形を選ぶ。`json`（既定）か `text`。それ以外の値では起動しない（ADR-012）。既定は 1.2.x までは `text` だった。テキストのログのままにしたい環境は `LOG_FORMAT=text` を指定する。
