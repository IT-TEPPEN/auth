# apitest の網羅性の整理（2026-12）

API（`docs/api/README.md`、`backend/cmd/server/routes_audit_test.go` の `routeAudit`）と `apitest/tests` の対応、抜けている API とケース。
テストを書く範囲と順番は、これを見てから決める。

記号: ◎ 正常系・権限・入力まで十分 / ○ 主なケースはある / △ 一部だけ / × テストなし

## 1. API とテストの対応

### 共通・フレームワーク

| API | テスト | 判定 | 抜け |
| --- | --- | --- | --- |
| GET `/` | base/フレームワークの応答（ドキュメント） | ○ | ― |
| GET `/api/health-check` | base/health_check | ○ | ― |
| GET `/health` | なし | ― | Go 版の開発用。ほかのアプリは使わないので、テストは足さない |
| GET `/docs` `/redoc` `/docs/oauth2-redirect` `/openapi.json` | base/フレームワークの応答 | ○ | ― |
| 404・405・307・CORS・本文と引数の読み方 | base/フレームワークの応答、base/リクエストの本文と引数 | ◎ | `CORS_ALLOWED_ORIGINS` を設定したときの動き（別の設定でスタックを立てる必要あり） |

### 認証（`/api/auth`）

| API | テスト | 判定 | 抜け |
| --- | --- | --- | --- |
| POST `sign-up` | auth/サインアップとメール検証 | ◎ | ― |
| POST `sign-in` | auth/サインイン、auth/アカウントロック、base（Cookie） | ◎ | 無効にしたユーザー（ADR-013） |
| GET `sign-in` | auth/サインイン、auth/サインイン状態の内容、auth/JWKS | ◎ | 期限切れのアクセストークン |
| DELETE `sign-in` | auth/サインイン、base（Cookie を消す） | ○ | 未サインイン |
| POST `refresh` | auth/サインイン | △ | Cookie なし／一度使ったリフレッシュトークンをもう一度使う／無効にしたユーザー |
| GET `sign-in-from-token` | auth/サインイン状態の内容、base（Bearer の形だけ） | △ | **正常系がない**（fastauth が使う約束）。`usecase` が `aud` と違う／`usecase` がない（422）／改ざん・期限切れ／リフレッシュトークンを渡す |
| POST `users` | auth/ユーザー作成、auth/パスワード再設定 | ○ | 未サインイン（401）／入力チェック（メール形式・社員番号の桁など、400） |
| POST `validate-code` | auth/サインアップとメール検証 | ○ | 検証済みのユーザーが呼ぶ |
| POST `validate-email` | auth/サインアップとメール検証 | ○ | コード未発行（UAU006）／未サインイン |
| POST `reset-password-send-url` | auth/パスワード再設定 | ○ | 無効にしたユーザー（201 だがメールは届かない） |
| GET `validate-code` | auth/パスワード再設定 | ○ | `code` がない（422）／無効にする前に送ったリンク |
| POST `reset-password` | auth/パスワード再設定 | ○ | 無効にする前に取った `reset_token` |
| PATCH `password` | auth/サインイン、base/リクエストの本文と引数 | ◎ | ― |

### ユーザー（`/api/users`）

| API | テスト | 判定 | 抜け |
| --- | --- | --- | --- |
| GET `/users` | user/ユーザー情報 | △ | **`status` での絞り込み（Go 版で追加）**／既定で無効なユーザーを外す／`status` の不正値（422 `enum`）／起動時の管理者が一覧に出ない（Python 版と同じ動き） |
| GET `/users/{id}` | user/ユーザー情報、base（パスの整数） | ○ | **`status` 項目（Go 版で追加）**／ユーザー情報が未登録のユーザー（404 UAU013） |
| POST `/users` | user/ユーザー情報 | ○ | 2回目の登録（409 UUI002。Go 版で決めたコード。Python 版は DB のエラー）／未サインイン |
| PATCH `/users` | user/ユーザー情報 | ○ | ユーザー情報が未登録のユーザー |
| PATCH `/users/{id}/admin/{is_admin}` | user/管理者権限の変更 | ○ | 未サインイン／`is_admin` が 0・1 以外（今は 2 も解除になる。直すかは 6 章） |
| PATCH `/users/{id}/active/{is_active}` | なし | **×** | すべて（2 章） |

### 組織（`/api/organizations`）

| API | テスト | 判定 | 抜け |
| --- | --- | --- | --- |
| GET `/organizations` | organization/組織の参照 | ○ | ― |
| POST `/organizations` | organization/組織の追加と削除 | ◎ | ― |
| GET `/organizations/{id}` | organization/組織の参照 | ○ | 無効なユーザーを `users` から外す／起動時の管理者は `users` に出る（一覧と違う） |
| DELETE `/organizations/{id}` | organization/組織の追加と削除 | ◎ | メンバーがいる組織を消したときの動き |
| GET `…/parents` `…/children` | organization/組織の参照 | ◎ | ― |
| GET `…/members` | organization/組織の参照 | ○ | 無効なユーザーを外す |
| POST `…/members` | organization/メンバーの割り当て | ◎ | ― |
| DELETE `…/members/{user_id}` | organization/メンバーの割り当て | ○ | パスの組織とユーザーの所属が違うとき（Python 版と同じく、組織 ID を見ずに解除する。6 章） |

### サイト・OGP

| API | テスト | 判定 | 抜け |
| --- | --- | --- | --- |
| GET `/sites` | site/サイトの管理 | ○ | ― |
| POST `/sites` | site/サイトの管理 | ○ | URL の入力チェック（空・形式）／同じ URL の二重登録 |
| DELETE `/sites/{id}` | site/サイトの管理 | ◎ | ― |
| GET `/ogp` | site/OGPの取得 | ◎ | ― |

### 他アプリ用トークン（`/api/tokens`）

| API | テスト | 判定 | 抜け |
| --- | --- | --- | --- |
| POST `/tokens` | token/他アプリ用トークン | ◎ | `usecase` がない |
| POST `/tokens/refresh` | token/他アプリ用トークン、base（Bearer がない） | △ | 改ざん・でたらめのトークン／発行時と違う `usecase`／**セッションを削除した後**／無効にしたユーザー |
| GET `/tokens/my` | token/リフレッシュセッション | ◎ | ― |
| GET `/tokens` | token/リフレッシュセッション | ○ | 未サインイン |
| DELETE `/tokens/my/key/{key_id}` | token/リフレッシュセッション | △ | **消したセッションのリフレッシュトークンが使えなくなること**（今は一覧から消えることだけ見ている） |
| GET `/tokens/jwks` | auth/JWKS | ◎ | ― |

### システムユーザー（`/api/v2`）

| API | テスト | 判定 | 抜け |
| --- | --- | --- | --- |
| GET `system-users` | system_user/一覧取得 | ○ | `is_active`・`is_deleted` での絞り込み（`is_deleted=true` で削除済みが出る）と不正値 |
| POST `system-users` | system_user/作成 | ◎ | ― |
| GET `system-users/{id}` | system_user/詳細取得 | ○ | 未サインイン／削除済みの詳細 |
| PATCH `system-users/{id}` | system_user/名前更新 | ○ | 名前の重複（409）／未サインイン |
| DELETE `system-users/{id}` | system_user/削除 | ◎ | 未サインイン／二重削除 |
| POST・DELETE `…/application-urls` | system_user/アプリケーションURLの管理 | ○ | 未サインイン／DELETE で存在しないシステムユーザー |
| GET `…/access-keys` | system_user/アクセスキーの管理 | ○ | 所有者以外の一般ユーザー（仕様確認。follow-ups の「要検討」）／存在しないシステムユーザー |
| POST `…/access-keys` | system_user/アクセスキーの管理 | ○ | 入力チェック（`name` の長さ、`expires_in_unit` の不正値、`expires_in` が 0 や負） |
| GET `…/access-keys/{key_id}` | system_user/アクセスキーの管理（ほかのテストの中で） | △ | 存在しないキー（404）／所有者以外 |
| PATCH `…/access-keys/{key_id}` | system_user/アクセスキーの管理 | ○ | 存在しないキー／`is_active` がない・null |
| DELETE `…/access-keys/{key_id}` | system_user/アクセスキーの管理 | ◎ | ― |
| POST `temporary-tokens` | system_user/トークンの生成 | ○ | 無効・期限切れのアクセスキー |
| POST `tokens` | system_user/トークンの生成 | ◎ | Authorization がない |

## 2. Go 版で足した API と動き（ADR-013）

`PATCH /api/users/{id}/active/{is_active}` と、それに伴う動きは apitest に 1 本もない。
Go の結合テスト（`backend/cmd/server/deactivation_integration_test.go` など）は、HTTP の主な流れと監査ログを見ているが、公開イメージに対する約束としては確かめていない。

足すケースの候補（エラーコードは `internal/account/httpapi/internal/errmap`）:

**A. API そのもの**
1. 管理者が無効にする → 200、`status: "deactivated"`、ほかの項目は変わらない（`original_user_fields` で比べる）
2. 有効に戻す → 200、`status: "active"`
3. 同じ指定を繰り返しても 200（何も変わらない）
4. 一般ユーザー → 403 `[UAU107]`
5. 自分自身 → 400 `[UAU018]`
6. 起動時の管理者 → 400 `[UAU019]`（user1 を管理者にしてから試す）
7. 存在しないユーザー → 404 `[UAU013]`
8. 未サインイン → 401 `[UTK102]`
9. `is_active` が 0・1 以外（`2`、`-1`、`abc`）→ 422 `literal_error`（`Input should be 0 or 1`）。2 が黙って「無効にする」にならないよう、2026-12 に直した

**B. 無効にしたときの影響**
1. サインインできない。応答はパスワード誤りと同じ 400 `[UAU007]`
2. Cookie のリフレッシュ（`POST /api/auth/refresh`）→ 401 `[UTK104]`
3. 他アプリ用のリフレッシュ（`POST /api/tokens/refresh`）→ 401 `[UTK104]`
4. `GET /api/tokens/my`・`GET /api/tokens` からそのユーザーのセッションが消える
5. 再設定メールを頼むと 201（有効なときと同じ）だがメールは届かない
6. 無効にする前に送ったリンク（`GET validate-code`）と取った `reset_token`（`POST reset-password`）が使えない（404 UAU009）
7. 発行済みのアクセストークンは期限まで使える（`GET /api/auth/sign-in` が 200）。ADR-013 の決めごとなので、`仕様確認_` として残すか決める
8. 発行済みのアクセストークンで `POST /api/tokens` を呼んだときの応答（新しいトークンは発行しない。状態コードは未確認）

**C. 一覧と詳細**
1. `GET /api/users` は既定で無効なユーザーを出さない（`user_id`・`email` 指定のときも）
2. `status=deactivated` で無効なユーザーだけ、`status=active` で有効なユーザーだけ
3. `status` の不正値（例 `deleted`）→ 422 `enum`
4. `GET /api/users/{id}` は無効なユーザーも返し、`status` が付く
5. 組織の `members` と詳細の `users` から外れる
6. 普段のユーザーの応答（作成・更新・割り当て・詳細）には `status: "active"` が付く。ロックされたユーザーも `active`

**D. 有効に戻したとき**
1. サインインできる
2. 取り消したセッションは戻らない（無効にする前のリフレッシュトークンは 401 のまま）
3. 組織の割り当て、管理者の権限、ユーザー情報がそのまま残る

ADR-013 の削除、システムユーザーの管理者、`force` はまだ実装がないので、実装と同じ PR でテストを足す。

## 3. 約束の決まりとの食い違い

項目を足すのはマイナー（テストは足された項目を外して比べる）。ところが、応答の形を丸ごと比べているテストがあり、項目を足すと落ちる。

| テスト | 比べ方 |
| --- | --- |
| auth/ユーザー作成 `test_正常系_管理者が作成したユーザーに案内メールが届く` | `set(created) == {"user_id", "email", "validated"}` |
| auth/サインアップとメール検証 `test_正常系_サインアップのレスポンス` | `res.json() == {...}` |
| organization/組織の追加と削除 `test_正常系_最上位の組織と子組織を追加できる` | `top.json() == {...}`、`child.json() == {...}` |
| organization/組織の参照 `test_正常系_組織一覧に…` | 一覧の要素を `== {...}` |
| organization/組織の参照 `test_正常系_組織の詳細に所属メンバーが含まれる` | `set(data["users"][0]) == {...}` |
| site/サイトの管理 `test_正常系_管理者はサイトを追加できURLは正規化される` | `created == {...}` |
| system_user/アクセスキーの管理（作成・一覧・有効無効） | `created == {...}`、`listed.json() == [...]`、`get(url).json() == {...}` |
| system_user/詳細取得・アクセスキーの管理 | `by_id(...) == by_id(...)`（キーの中身を丸ごと） |

ユーザーの応答だけは `original_user_fields` で外している。ほかの応答にも項目を足す予定（ADR-013 の 5 のシステムユーザーの管理者など）があるなら、同じ形の関数（例: 応答ごとの「1.0 からの項目」）にそろえるか、決める。
逆に、項目が「ない」ことを確かめたいところ（例: 一覧・詳細でアクセスキーの値 `access_key` を返さない）は、丸ごと比べるのではなく、その項目がないことを個別に確かめる形にする。

## 4. ドキュメントの抜け

無効化の API、`GET /api/users` の `status`、ユーザーの応答の `status` 項目が `docs/api/README.md` になかった。2026-12 に足した。

## 5. 順番の案

約束としての重さ（ほかのアプリが壊れるか）と、今テストがないことの危うさで並べた。

1. **ADR-013 の A・B・C・D**（2 章）。Go 版で足した約束で、テストが 1 本もない。リフレッシュを止めることは ADR-013 の要
2. **リフレッシュトークンを止める約束**: `DELETE /tokens/my/key` の後の `POST /tokens/refresh`、使い済みのリフレッシュトークン、改ざんしたトークン
3. **`GET /api/auth/sign-in-from-token` の正常系**と `usecase` 不一致。fastauth が使う約束で、正常系がない
4. **丸ごと比べているテストの見直し**（3 章）。項目を足す前に済ませておく
5. 未サインイン・入力チェック・404 の細かい抜け（1 章の「抜け」の残り）
6. `CORS_ALLOWED_ORIGINS` を設定したときの動き（別の設定でスタックを立てる）

## 6. 決めること

- **`PATCH /users/{id}/admin/{is_admin}` の 0・1 以外**: 今は 1 以外はすべて「解除」になる（`admin/2` も解除）。`active` と同じく 422 にしたいが、受け付けていた値を断るので、決まり上は意味の変更（メジャー）にあたる。画面は 0・1 しか送らない
- **メンバーの割り当て解除で組織 ID を見ない**: ユーザーは 1 つの組織にしか所属しないので、今は困らない。困るのは、古い画面から別の組織のメンバーを外してしまうとき（その間にほかの人が付け替えた）と、組織ごとの管理者（ADR-011）を入れたとき（A の管理者が、パスに A と書けば B のメンバーを外せる）。直すなら、所属が違うときは 404 にする。今は直さず、ADR-011 で組織ごとの権限を入れるときに一緒に決める
