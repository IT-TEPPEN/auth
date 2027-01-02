# API と設定

API の一覧と、入力・答えの形は、サーバーが返す仕様書（OpenAPI）を見る。ここには、仕様書に載らない、ほかのアプリとの約束と、運用で決める設定だけを書く。

| API | 仕様書 |
| --- | --- |
| `/api/v3`（新しい形。[ADR-018](../../adr/018-new-api-shape.md)） | サーバーの `/api/v3/openapi.json`（[ファイル](../../backend/internal/platform/httpx/v3/openapi.json)） |
| `/api`（1.0 からの形） | サーバーの `/docs`・`/openapi.json`。1.0 のまま変えない。1.0 のあとに足したものは下 |
| `/oauth2/*`（標準の形） | 下の「[ほかのアプリとの約束](#ほかのアプリとの約束)」 |

1.0 からの API の細かい動き（エラーメッセージ、権限、メール送信など）は、[`apitest`](../../apitest/)（HTTP だけで外から確かめるテスト）が正解になる。

### 1.0 のあとに `/api` に足したもの

| API | 内容 |
| --- | --- |
| `GET /api/users` の `status` | `active`（既定）・`deactivated`・`deleted` で絞り込む。ユーザーの詳細も `status` を返す |
| `PATCH /api/users/{id}/active/{is_active}` | 管理者が、ユーザーを無効にする（`0`）・有効に戻す（`1`）。その人だけが管理するものがあれば 409 で断り、`?force=1` で進める（ADR-013） |
| `DELETE /api/users/{id}` | 管理者が、ユーザーを削除する。409 と `?force=1` は無効化と同じ（ADR-013） |
| `GET /api/audit-events`・`/api/audit-events/export` | **やめる予定**（2.0.0 でなくす）。`/api/v3/audit-events` に移る（ADR-018 の 5） |

## 認証

| 認証情報 | 使えるところ |
| --- | --- |
| Cookie（サインインで発行。HttpOnly） | `/api`・`/api/v3`（秘密の取り出しのほか） |
| 標準形式のアクセストークン（ADR-020）。`Authorization: Bearer <トークン>` で送る | システムユーザーが、認証アプリの API（宛先は `<ISSUER_URL>/api`）を読む：ユーザー（`users:read`）、組織（`organizations:read`）、サイトの一覧（`sites:read`）。秘密の取り出しは、`/api/v3` の仕様書 |
| 旧形式のアクセストークン（`POST /api/tokens` で発行。`Bearer`） | `GET /api/auth/sign-in-from-token` と `POST /api/tokens/refresh` だけ |

- 標準形式のトークンを送ると、それだけで決まる。正しくなければ、認証の要らない API でも 401 で断り、Cookie も見ない。スコープが足りなければ 403（`UTK402`）。どちらも `WWW-Authenticate` を付ける（RFC 6750）。
- 標準形式のトークンの期限切れは 401（`UTK202`）。Cookie の期限切れは 400。
- 標準形式でない Bearer は、送らなかったのと同じに扱う。
- ユーザーと組織の参照は、今は認証なしでも読める。`API_AUTH_REQUIRED=true` にすると、401（`UTK102`）で断る。`teppen-fastauth` は、0.4.0 からトークンを付けて呼ぶ。

## ほかのアプリとの約束

`clients/` のライブラリを使うアプリは、読まなくてよい（ライブラリが守る）。

### アプリの公開鍵（`<アプリの URL>/auth-setup/jwks.json`）

持ち主が画面でアプリの承認を申し込むと（ADR-026 の 8）、認証アプリのサーバーが、ここから公開鍵を取る。JWK Set（RFC 7517）に鍵を 1 つだけ置き、秘密の項目は入れない。鍵は RSA（2048 ビット以上）・P-256・Ed25519。転送には従わず、5 秒・64 KB まで。URL のないアプリは、持ち主が公開鍵（JWK の JSON）を画面に貼る。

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

承認されたアプリが、できることと使ってよい場所を絞ったトークンを取り、ほかのもの（AI エージェントなど）に渡す（ADR-015）。`TEMPORARY_TOKENS_ENABLED=true` のときだけ。上の「システムユーザーのトークン」に、次を足して送る。

| 項目 | 内容 |
| --- | --- |
| `authorization_details` | 許すこと。1 つ以上のオブジェクトの JSON の配列（RFC 9396） |
| `expires_in` | 期限（秒。1〜3600）。省くと、システムユーザーのトークンと同じ |

1 つのオブジェクトは、「この操作を、この対象に、この条件で」と読む。組み合わせを分けたいときは、オブジェクトを足す。

```json
[{
  "version": 1,
  "type": "https://auth.example/apis/api-Ab12Cd34",
  "actions": ["read_issue", "comment_issue"],
  "targets": {"project": "team/app", "issues": [12]},
  "conditions": {"source_networks": ["10.20.0.0/16"]}
}]
```

| 項目 | 意味 | 中身を決める | 認証アプリが確かめること |
| --- | --- | --- | --- |
| `version` | この表の形の版 | 認証アプリ | `1` であること |
| `type` | どの API への許可か | 認証アプリ | `resource` と同じ識別子であること |
| `actions` | してよい操作 | 受け手の API | 空でない文字列が 1 つ以上あること |
| `targets` | 操作してよい対象 | 受け手の API | オブジェクトであること。中身は見ない |
| `conditions` | 受け入れる条件 | 認証アプリ | 下の項目だけがあること |
| `conditions.source_networks` | トークンを使ってよい場所 | 認証アプリ | CIDR が 1 つ以上あること。`/8` より広い範囲は断る |

- すべて必須。ほかの項目があれば断る。
- 受け手の API は、`actions` と `targets` の書き方を、使う人に知らせておく。知らない `version`・操作・対象があれば、読み飛ばさずに断る。
- 許すことは、監査ログにそのまま残り、受け手に渡る。秘密は書かない。
- `scope` は付けない。システムユーザーは、受け手の API のスコープを 1 つ以上使えなければならない。
- 答えは `access_token`・`token_type`・`expires_in`・`authorization_details`。`scope` はない。
- **できることも、スコープも、トークンには入っていない。** 一時トークンに対応していない API は、スコープが足りないトークンとして断る。対応する API は、次の口で聞く。

エラーは、システムユーザーのトークンと同じものに、次を足す。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_authorization_details` | 400 | 上の形でない。`TEMPORARY_TOKENS_ENABLED` が `false` |
| `invalid_request` | 400 | `expires_in` が 1〜3600 でない |
| `invalid_scope` | 400 | `scope` を付けた |

### 一時トークンを確かめる（`/oauth2/introspect`）

一時トークンで呼ばれた API が、そのトークンが今も有効か、何をどこからしてよいかを聞く（RFC 7662。ADR-015 の 4）。`TEMPORARY_TOKENS_ENABLED=true` のときだけ。聞けるのは、承認されたアプリが、自分の API 宛てのトークンについてだけ。`POST /oauth2/introspect` に、次を `application/x-www-form-urlencoded` の本文で送る。

| 項目 | 内容 |
| --- | --- |
| `token` | 受け取った一時トークン |
| `client_assertion_type` | `urn:ietf:params:oauth:client-assertion-type:jwt-bearer` |
| `client_assertion` | 承認された鍵で署名した JWT。`iss` と `sub` がアプリの ID、ほかは「システムユーザーのトークン」の `assertion` と同じ |

有効なとき：

```json
{
  "active": true,
  "iss": "https://auth.example",
  "sub": "sysuser-Ab12Cd34",
  "client_id": "app-Ef56Gh78",
  "aud": ["https://auth.example/apis/api-Ab12Cd34"],
  "token_type": "Bearer",
  "jti": "…",
  "iat": 1798761600,
  "exp": 1798762200,
  "scope": "issues:read issues:write",
  "authorization_details": [{"version": 1, "…": "…"}]
}
```

- `sub` と `client_id` は、トークンを渡した側のシステムユーザーとアプリ。
- `scope` は、渡した側が、この API で今使えるスコープ。トークンができることの上限になる。
- `authorization_details` は、渡した側が書いたまま（形は上の表）。
- `jti` は、認証アプリの監査ログと、API の記録を突き合わせるのに使う。

それ以外は、ステータス 200 で `{"active":false}` だけを返し、理由は見せない。期限切れ、ほかの API 宛て、一時トークンでない、渡した側のアプリが止められたか承認を外された、渡した側のシステムユーザーが止められたか、この API のスコープを 1 つも使えなくなった、のどれか。

**聞いた API がすること**：

1. 操作のたびに聞く。答えを使い回さない。聞けなければ、操作を断る。
2. 呼び出し元の IP アドレスが `conditions.source_networks` のどれかに入ること、操作と対象が `actions` と `targets` に入ること、操作に要るスコープが `scope` に入ることを、すべて確かめる。呼び出し元が自由に書けるヘッダー（`X-Forwarded-For` など）を、そのまま信じない。
3. `active` が `false` なら 401、確かめたことに外れるなら 403 で断る。

| `error` | ステータス | いつ |
| --- | --- | --- |
| `invalid_client` | 401 | `client_assertion` を確かめられない。アプリが承認されていないか、止められている |
| `invalid_client` | 400 | `client_assertion` がない（`client_id` だけを送った） |
| `invalid_request` | 400 | 項目が足りない・2 つ以上ある |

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

- `/api/v3`：RFC 9457 の `application/problem+json`。項目とコードは ADR-018 の 3。
- `/oauth2/*`：RFC 6749 の 5.2 の形（上の各節）。
- `/api`：次の 3 つの形。

```json
// 業務エラー（400 / 401 / 403 / 404 / 409）: 先頭にエラーコードが付く
{"detail": "[UTK102] トークンがありません。"}

// 入力チェックのエラー（400）
{"detail": [{"msg": "1文字以上で入力してください。", "name": "username", "type": "string_too_short"}]}

// クエリパラメータの欠落など（422）
{"detail": [{"loc": ["query", "url"], "type": "missing", "msg": "Field required", "input": null}]}
```

## 設定（環境変数）

| 環境変数 | 既定 | 用途 |
| --- | --- | --- |
| `ISSUER_URL` | （必須） | 認証アプリの公開 URL（下） |
| `DB_PG_HOST`・`DB_PG_USER`・`DB_PG_PASSWORD`・`DB_PG_NAME` | （必須） | PostgreSQL の接続先。`DB_PG_HOST` はポートを付けてもよい。開発では代わりに `DATABASE_URL` でもよい |
| `JWT_ISS` | | 旧形式のトークンの `iss` |
| `APP_ADMIN_EMAIL`・`APP_ADMIN_PASSWORD` | 作らない | 起動時に作る管理者 |
| `MAIL_FROM`・`SMTP_HOST`・`SMTP_PORT` | `SMTP_PORT` は `25` | 送信元と SMTP サーバー（STARTTLS）。`MAIL_FROM` か `SMTP_HOST` がなければ、送らずにログに出す |
| `SMTP_TLS_VERIFY` | `false` | `true` で、SMTP サーバーの証明書を検証する |
| `AP_HOST` | | メール本文のリンクのホスト名 |
| `APP_NAME` | `共通認証アプリ` | メールの件名の先頭に付けるアプリ名 |
| `ADMIN_MAILING_LIST` | | メール本文に載せる問い合わせ先 |
| `ACCESS_TOKEN_LIMIT` | `60` | アクセストークンの有効期限（分）。60 より大きくしても、標準形式のトークンは 60 分 |
| `REFRESH_TOKEN_LIMIT` | `10080` | 旧形式のリフレッシュトークンの有効期限（分） |
| `SECRET_KEY_LIFESPAN` | `1440` | 旧形式の署名鍵を作り直す間隔（分） |
| `ALLOWED_APPLICATION_HOSTS` | すべて | `POST /api/tokens` でトークンを発行してよいアプリ（カンマ区切り、大文字小文字は区別しない） |
| `CORS_ALLOWED_ORIGINS` | すべて | API を呼び出してよいブラウザのオリジン（カンマ区切り）。本番では必ず設定する（[設計の懸念](../design-concerns.md) の 9） |
| `OIDC_ENABLED` | `false` | `true` で SSO を使えるようにする。`KMS_KEY_ID` が要る。入れる前にすることは [upgrade](../upgrade.md) |
| `API_AUTH_REQUIRED` | `false` | `true` で、ユーザーと組織の参照を、認証なしなら断る（下） |
| `KMS_KEY_ID` | | 標準形式の署名の鍵を暗号化する AWS KMS の鍵（下） |
| `SECRETS_ENABLED` | `false` | `true` で、秘密の保管とグループを使えるようにする。`SECRETS_KMS_KEY_ID` が要る。入れる前にすることは [upgrade](../upgrade.md) |
| `SECRETS_KMS_KEY_ID` | | 預かった秘密を暗号化する AWS KMS の鍵（下） |
| `TEMPORARY_TOKENS_ENABLED` | `false` | `true` で、一時トークンを発行し、受け手が確かめられるようにする。まだ入れない（[upgrade](../upgrade.md)） |
| `LOG_FORMAT` | `json` | `json` か `text` |
| `PORT` | `8080`（配布するイメージは `8000`） | 待ち受けるポート |
| `FRONTEND_DIR` | `./frontend/dist`（配布するイメージは設定済み） | 画面のファイルの置き場所。空なら画面を返さない |
| `ALLOW_HTTP_URLS` | `false` | `true` で、本番でも http の URL を許す（下） |
| `APP_ENV` | `production` | `development` で、本番で使ってはいけない設定（http の `ISSUER_URL`、`LOCAL_KMS_KEY`、`OIDC_PKCE_OPTIONAL_CLIENTS`）を許す |
| `LOCAL_KMS_KEY` | | 開発とテスト用。KMS の代わりに使う鍵（32 バイトの base64。例：`openssl rand -base64 32`） |
| `OIDC_PKCE_OPTIONAL_CLIENTS` | | 開発用。PKCE を付けなくてよいアプリの `client_id`（カンマ区切り。OpenID の適合性テストのため） |

決まりに合わない値では、理由を出して起動しない。

- **`ISSUER_URL`**：標準形式のトークンの `iss` と、API の識別子（`<ISSUER_URL>/api`・`<ISSUER_URL>/apis/<API の ID>`）のもと。https の URL で、末尾の `/` は付けない（例：`https://auth.example.internal`）。**使い始めたら変えない**：変えると、識別子がすべて変わり、アプリの設定も直すことになる。
- **`ALLOW_HTTP_URLS`**：`ISSUER_URL` と、API の識別子・アプリの URL に効く。受け手が署名の公開鍵を http で取るので、途中で鍵をすり替えられないネットワークでだけ使う。OIDC のライブラリには、http の issuer を断るものがある。
- **`KMS_KEY_ID`・`SECRETS_KMS_KEY_ID`**：鍵の ID・ARN・エイリアス（例：`alias/auth`）。リージョンと資格情報は AWS の既定（ECS では `AWS_REGION` とタスクロール）を使い、タスクロールには `kms:GenerateDataKey` と `kms:Decrypt` だけを許す。
  - 2 つは別の鍵にする。秘密用の鍵だけを無効にすれば、サインインを止めずに、秘密の取り出しだけを止められる（ADR-016 の 3）。
  - `KMS_KEY_ID` がないか KMS に届かないと、エラーのログを出して起動する。画面と旧形式のトークンは動き、標準形式のトークンは `server_error`（500）になる。
- **`API_AUTH_REQUIRED`**：入れる前に、認証なしで呼ぶアプリがなくなったのを、リクエストのログで確かめる（探し方は [upgrade](../upgrade.md)）。
