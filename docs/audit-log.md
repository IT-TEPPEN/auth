# 監査ログの操作の一覧

監査ログ（`audit_events`）に残す操作と、それぞれの中身。決まりは [ADR-012](../adr/012-audit-log-logging-and-masking.md) の 4。

- どの API がどの操作を残すかは、`backend/cmd/server/routes_audit_test.go` の `routeAudit` にある。
- 操作の名前は、各コンテキストのユースケース（`internal/*/app/audit.go`）で定義する。この一覧に載っていない操作をコードに足すと、テスト（`TestAuditActionsAreDocumented`）が落ちる。
- 管理者は、管理者メニューの「監査ログ」で見られる（期間・誰が・何に対して・操作・結果で絞り込み、CSV で書き出す）。API は `GET /api/v3/audit-events` と `GET /api/v3/audit-events/export`（`docs/api` を参照。旧 `/api/audit-events` はやめる予定）。

## 共通

| 項目 | 内容 |
| --- | --- |
| `actor_type`・`actor_id` | `user`（サインインしたユーザー）・`anonymous`（サインインしていない人）・`system`（サーバー自身）・`system_user` |
| `target_type`・`target_id` | `users/<ユーザー ID>`・`sessions/<セッションのキー>`・`organizations/<組織 ID>`・`sites/<サイト ID>`・`system_users/<sysuser-…>`・`access_keys/<キーの ID>`（1.4.0 までの記録だけ）・`signing_keys/<kid>`・`apis/<api-…>`・`apps/<app-…>`・`groups/<group-…>`・`secrets/<secret-…>` |
| `result` | `success`・`failure`・`denied`（権限がなく断った。下の「権限がなく断った操作」） |
| `details` の `before`・`after` | 変わった項目だけ。アカウントの項目は `email`・`email_verified`・`is_admin`・`is_locked`・`status`・`employee_num`・`last_name`・`first_name`・`phs_number`・`organization_id`。パスワードは残さない |

## 認証（`auth:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `auth:sign_in` | サインイン | 成功は本人、失敗は `anonymous` | `email_not_found`・`incorrect_password`・`account_locked`・`account_deactivated` | 失敗のとき `email` |
| `auth:sign_out` | サインアウト（画面からは、セッションが消えたときだけ。アプリから（`/oauth2/logout`）は、ブラウザーが本人のもので、サインインを止めたとき。`target` は `users/<ユーザー ID>`） | 本人 | | アプリからのとき `client_id` |

## ユーザー（`users:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `users:create` | サインアップ（`anonymous`）、管理者による作成（管理者） | 左のとおり | | `after` にアカウントの全項目 |
| `users:lock` | サインインに 5 回続けて失敗した | `system` | | `is_locked` の前後 |
| `users:send_verification_code` | メールアドレスの検証コードを送った | 本人 | | |
| `users:verify_email` | 検証コードを確かめた | 本人 | `code_missing`・`code_mismatch`・`code_reissued`（間違いが続いたか期限切れで、新しいコードを送った） | 成功のとき `email_verified` の前後 |
| `users:change_password` | パスワードの変更（今のパスワードを入れる） | 本人 | `incorrect_password` | ロックが外れたとき `is_locked` の前後 |
| `users:request_password_reset` | パスワード再設定のリンクを送った | `anonymous` | `email_not_found`・`account_deactivated`（無効のアカウント。リンクは送らないが、応答は有効なときと同じ） | 失敗のとき `email` |
| `users:open_password_link` | メールのリンクを開いた（コードを、パスワード設定用のトークンに交換した） | `anonymous` | | `purpose`（再設定か、管理者が作ったユーザーの最初の設定か） |
| `users:set_password` | リンクからパスワードを設定した | `anonymous` | | ロックが外れたとき `is_locked` の前後 |
| `users:register_profile` | サインアップの後に、ユーザー情報を登録した | 本人 | | 登録した項目の前後 |
| `users:update_profile` | ユーザー情報の変更 | 本人 | | 変わった項目の前後 |
| `users:grant_admin`・`users:revoke_admin` | 管理者権限の付け外し | 管理者 | | `is_admin` の前後 |
| `users:assign_organization`・`users:unassign_organization` | 組織への割り当てと外し | 管理者 | | `organization_id` の前後 |
| `users:deactivate`・`users:reactivate` | ユーザーの無効化と、有効に戻す（変わったときだけ。ADR-013） | 管理者 | | `status` の前後。無効化では、取り消したセッションの数（`revoked_sessions`）と、強制で一緒に止めたシステムユーザーの ID（`deactivated_system_users`。あったときだけ） |
| `users:delete` | ユーザーの削除（論理削除。削除したときだけ。ADR-013） | 管理者 | | `status` の前後、取り消したセッションの数（`revoked_sessions`）、強制で一緒に削除したシステムユーザーの ID（`deleted_system_users`。あったときだけ） |

## セッション（`sessions:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `sessions:delete` | 他アプリのセッションを、一覧から消した（消えたときだけ） | 本人 | | |

## 組織（`organizations:`）・サイト（`sites:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `organizations:create` | 組織の追加 | 管理者 | | `name`・`parent_id`（最上位なら null） |
| `organizations:delete` | 組織の削除 | 管理者 | | `name` |
| `sites:create` | サイトの登録 | 管理者 | | `url` |
| `sites:delete` | サイトの削除 | 管理者 | | `url` |

## システムユーザー（`system_users:`）

アプリが持つシステムユーザー（ADR-026）。1.4.0 までの記録には、アプリを持たない古いシステムユーザーと、そのアクセスキーの操作（`access_keys:create`・`access_keys:update`・`access_keys:delete`）もある。

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `system_users:read` | 管理者・システムユーザーの管理者・アプリの持ち主のどれでもない人が、システムユーザーか、その割り当てられるスコープを見ようとした（断ったときだけ残す。見たことは残さない） | 本人 | `not_allowed` | |
| `system_users:create` | システムユーザーの作成 | 作った人（アプリの持ち主で、最初の管理者になる） | | `app_id`・`name` |
| `system_users:update` | 名前の変更・スコープの割り当て（変わったときだけ。ADR-026 の 8）。権限がなく断った変更は、何を変えようとしたかによらず、これで残す | 管理者かシステムユーザーの管理者 | | `name` の前後、`scopes`（`api_id`・`scope` の一覧）の前後 |
| `system_users:deactivate`・`system_users:reactivate` | システムユーザーを止める・動かす（変わったときだけ。ADR-013）。ユーザーを強制で無効にして止めたときも残す | 管理者かシステムユーザーの管理者（強制のときは、ユーザーを無効にした管理者） | | `is_active` の前後 |
| `system_users:add_manager` | システムユーザーの管理者を足す（足したときだけ。ADR-013） | 管理者かシステムユーザーの管理者 | | `account_id`（足したユーザー） |
| `system_users:remove_manager` | システムユーザーの管理者を外す（ADR-013）。ユーザーを削除して、管理者から外したときも残す（actor はユーザーを削除した管理者） | 管理者かシステムユーザーの管理者 | | `account_id`（外したユーザー） |
| `system_users:delete` | システムユーザーの削除（論理削除）。ユーザーを強制で削除して、一緒に削除したときも残す | 管理者かシステムユーザーの管理者（強制のときは、ユーザーを削除した管理者） | | `name` |

## システムユーザーのトークン（`system_user_tokens:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `system_user_tokens:issue` | アプリが、システムユーザーのトークンを取った（`POST /oauth2/token`。ADR-026 の 8）。`target` は `system_users/<sysuser-…>` | そのシステムユーザー | | `jti`・`client_id`（アプリ）・`sub`・`aud`・`scope`。ほかに渡す一時トークン（ADR-015）では、`scope` の代わりに、`authorization_details`（できることと、使ってよい場所）・`expires_at` |
| 同上（`denied`） | アプリの署名は正しいが、断った。アプリが承認されていないときと、署名を確かめられないときは、どのアプリか分からないので残さない（リクエストログに出る） | `anonymous`（アプリが挙げたシステムユーザーが、そのアプリのものとは限らないため） | `not_allowed` | `client_id`・`sub`・`aud`・`scope`（形が正しくないものは空）・`refused`（断ったところ。`sub`・`resource`・`scope`） |

## サインインした人のトークン（`user_tokens:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `user_tokens:issue` | アプリが、認可コードかリフレッシュトークンを、サインインした人のトークンに換えたか、アクセストークンをほかの API 宛てに換えた（`POST /oauth2/token`。ADR-010 の 2・2.1、ADR-027 の 7）。`target` は `users/<ユーザー ID>` | 本人 | | `grant_type`（`authorization_code`・`refresh_token`・`urn:ietf:params:oauth:grant-type:token-exchange`）・`jti`（出したアクセストークン）・`client_id`（アプリ）・`aud`・`scope`。アクセストークンの交換では、`subject_jti`（換える前のトークン）も。呼ばれたアプリが受け取ったトークンを換えたときは、`actors`（呼んでいるアプリから、本人がサインインしたアプリまで）も |
| 同上（`denied`） | アクセストークンの交換で、アプリ本人と渡されたトークンは確かめられたが、許されていないので断った。トークンやサインインが終わっているときと、アプリを確かめられないとき（承認を外された・止められたアプリを含む）は残さない（リクエストログに出る） | 本人 | `not_allowed` | `grant_type`・`client_id`（アプリ）・`aud`・`scope`（頼んだもの。形が正しくなければ空）・`subject_jti`（渡されたトークン）・`refused`（断った理由。`resource`：その API を許されていないか、API がない、`scope`：スコープを許されていない、`approval`：途中で通ったアプリの承認が外されたか、止められた、`actors`：通ったアプリが多すぎる）。呼ばれたアプリの交換では、`actors`（成功のときと同じ）も。`approval` のときは、`not_approved`（そのアプリ）も |
| 同上（`failure`） | 交換できる宛先でないアクセストークンが、交換に送られてきた。断るだけで、何も止めない。アプリの組み込みの誤りか、盗んだトークンか、`issued_to` と `issued_for` で見分ける。`target` はトークンの本人 | `anonymous` | `token_of_another_api` | `client_id`（送ってきたアプリ）・`issued_to`（トークンを出したアプリ）・`issued_for`（トークンの宛先）・`subject_jti` |
| 同上（`failure`） | ほかのアプリに出したアクセストークンが、交換に送られてきた（ADR-010 の 2.1）。断るだけで、何も止めない。`target` はトークンの本人 | `anonymous` | `token_of_another_app` | `client_id`（送ってきたアプリ）・`issued_to`（トークンを出したアプリ）・`subject_jti` |
| 同上（`failure`） | 一度使った認可コードが、また送られてきた。断り、そのコードから出したリフレッシュトークンを止める。サインインは止めない（ADR-010 の 2） | `anonymous` | `code_reused` | `client_id`（送ってきたアプリ）・`issued_to`（コードを出したアプリ） |
| 同上（`failure`） | 入れ替えてから 30 秒を過ぎたリフレッシュトークンが、また送られてきた。断り、そのサインインから出たリフレッシュトークンをすべて止める。サインインは止めない（ADR-027 の 5・7） | `anonymous` | `refresh_token_reused` | `client_id`（送ってきたアプリ）・`issued_to`（トークンを出したアプリ） |
| `user_tokens:stop` | 本人が、アプリの持つ自分のリフレッシュトークンを止めた（ADR-027 の 5）。`target` は `users/<ユーザー ID>`。止めるトークンがなければ残さない | 本人 | | `client_id`（アプリ）・`stopped`（止めた数） |

## 署名の鍵（`signing_keys:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `signing_keys:create` | 標準形式の署名の鍵を作った（最初の鍵と、次の鍵。失効・入れ替えのあとの新しい次の鍵も。ADR-021） | `system` | | `purpose`・`signing_from`・`signing_until`。秘密鍵は残さない |
| `signing_keys:list` | 管理者でない人が鍵の一覧を見ようとした（断ったときだけ残す。管理者が見たことは残さない） | 本人 | `not_allowed` | |
| `signing_keys:revoke` | 管理者が鍵を失効させた（ADR-021 の 4）。`target_id` は失効させた鍵 | 管理者 | `not_allowed` | `purpose`・`state`（失効させる前の状態）・`promoted`（代わりに署名に上がった次の鍵。署名に使っていた鍵を失効させたときだけ） |
| `signing_keys:rotate` | 管理者が次の鍵を今すぐ署名に使った。`target_id` は署名に上がった鍵 | 管理者 | `not_allowed` | `purpose`・`previous`（それまで署名に使っていた鍵。これからは確かめるだけ） |

## API（`apis:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `apis:create` | アプリの API（トークンの受け手）を作った（ADR-026 の 1）。起動のときに認証アプリ自身の API（認証アプリと秘密の保管）を登録したときも（actor は `system`。ADR-025 の 4） | 管理者かアプリの持ち主、`system` | `not_allowed` | `app_id`（認証アプリ自身の API にはない）・`scopes`（スコープの名前）・`on_request_scopes`・`on_request_by_approved_app_scopes`（許し方がそれぞれ `on_request`・`on_request_by_approved_app` のスコープの名前）。識別子は ID と `ISSUER_URL` から決まるので残さない |
| `apis:update` | API を変えた（何も変わらなければ残さない）。`target_id` は変えた API。起動のときに認証アプリ自身の API をコードに合わせたときも（actor は `system`） | 管理者かアプリの持ち主、`system` | `not_allowed` | `before`・`after`（変わった項目だけ）。人：`name`・`description`・`scopes`（スコープの名前。説明だけの変更は残さない）・`on_request_scopes`・`on_request_by_approved_app_scopes`。`system`：`scopes`・`on_request_scopes`・`on_request_by_approved_app_scopes` |

## アプリ（`apps:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `apps:create` | アプリを作った（ADR-026 の 1） | 作った人（最初の持ち主になる） | | `name`・`url` |
| `apps:update` | 名前・説明・URL を変えた（何も変わらなければ残さない）。URL を変えると、待っていた承認の申し込みは取り消す（別には残さない） | 管理者かアプリの持ち主 | `not_allowed` | `before`・`after`（変わった項目だけ。`name`・`description`・`url`） |
| `apps:add_owner`・`apps:remove_owner` | 持ち主を足した・外した（変わったときだけ。ユーザーの削除で外れたときも残す） | 管理者かアプリの持ち主 | `not_allowed` | `account_id`（足した・外した人） |
| `apps:create_sso` | アプリの SSO の設定を作った（ADR-010 の 1.1） | 管理者かアプリの持ち主 | `not_allowed` | `client_type`・`redirect_uris`・`post_logout_redirect_uris` |
| `apps:update_sso` | SSO の設定を変えた（何も変わらなければ残さない） | 管理者かアプリの持ち主 | `not_allowed` | `before`・`after`（変わった項目だけ。`client_type`・`redirect_uris`・`post_logout_redirect_uris`）・`removed_client_secrets`（public に変えて消えた client_secret の ID。あったときだけ） |
| `apps:issue_client_secret` | client_secret を発行した（値もハッシュも残さない） | 管理者かアプリの持ち主 | `not_allowed` | `client_secret_id`・`name`・`expires_at` |
| `apps:enable_client_secret`・`apps:disable_client_secret` | client_secret を有効に戻した・無効にした（変わったときだけ） | 管理者かアプリの持ち主 | `not_allowed` | `client_secret_id`・`name` |
| `apps:remove_client_secret` | client_secret を消した | 管理者かアプリの持ち主 | `not_allowed` | `client_secret_id`・`name` |
| `apps:request_approval` | 持ち主が、アプリの承認を申し込んだ（ADR-026 の 8） | アプリの持ち主 | `not_allowed` | `key_thumbprint`（申し込んだ鍵の指紋。RFC 7638）・`app_url`（鍵を取ったアプリの URL。持ち主が貼ったものは空文字）・`repository_url` |
| `apps:approve` | 管理者がアプリを承認した（ADR-026 の 8）。承認済みのアプリは鍵を入れ替える | 管理者 | `not_allowed` | `key_thumbprint`（承認した鍵の指紋。RFC 7638）・`app_url`・`repository_url`・`replaced_key_thumbprint`（入れ替える前の鍵。入れ替えたときだけ） |
| `apps:reject_approval` | 管理者が、アプリの承認の申し込みを断った | 管理者 | `not_allowed` | `key_thumbprint`・`app_url`・`repository_url` |
| `apps:withdraw_approval` | 管理者がアプリの承認を外した。鍵も消す。`on_request_by_approved_app` で許した許可は、許可を変えずに止まる（許可ごとには残さない。ADR-026 の 8） | 管理者 | `not_allowed` | `key_thumbprint`（消した鍵） |
| `apps:stop` | 管理者がアプリを止めた（ADR-026 の 4）。リフレッシュトークンも止まる。もう止まっていれば残さない | 管理者 | `not_allowed` | |
| `apps:resume` | 管理者が、止めたアプリを再開した。止まっていなければ残さない | 管理者 | `not_allowed` | |
| `apps:consent` | 本人が同意画面で、管理者が承認していないアプリにスコープを許した（ADR-026 の 5）。今まで許したものに足すときだけ残す | 本人 | | `scopes`（許しているすべて）・`added_scopes`（今回足したもの）。どちらも `api_id`・`scope` の一覧（同じ名前のスコープを持つ API を見分けるため。`openid` などは認証アプリ自身の API のもの） |
| `apps:revoke_consent` | 本人が、アプリに許したものをすべて取り消した（ADR-026 の 5）。何も許していなければ残さない | 本人 | | `scopes`（取り消したもの。`api_id`・`scope` の一覧） |
| `apps:read_approval_requests` | 管理者でない人が、承認の申し込みの一覧を読もうとした（断ったときだけ残す） | 本人 | `not_allowed` | |
| `apps:read` | 持ち主でない人が、アプリか、その SSO の設定を見ようとした（断ったときだけ残す。見たことは残さない） | 本人 | `not_allowed` | |

- アプリの操作では、権限がアプリの持ち主で決まるので、アプリがあるかを先に確かめる（ないアプリは、権限がなくても 404 で、記録しない）。

## スコープの許可（`grants:`）

アプリが API のスコープを使う許可（ADR-026 の 3）。`target_id` は許可。申し込みを断ったときだけは、申し込もうとしたアプリ（`target_type` は `apps`）。

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `grants:request` | アプリの持ち主が、API のスコープを使いたいと申し込んだ。断られた申し込みを出し直したときも（申し込み中か許されたものは何も変わらないので残さない） | 管理者かアプリの持ち主 | `not_allowed` | `app_id`・`api_id`・`scope`・`mode`（`delegated`：人の代わりに使う、`system_user`：システムユーザーで使う） |
| `grants:approve`・`grants:reject` | 申し込みを許した・断った（変わったときだけ）。許し方が `on_request` のスコープと、承認したアプリが申し込んだ `on_request_by_approved_app` のスコープは、申し込むとすぐ許し、`grants:request` に続けて `grants:approve` を残す（actor は `system`） | 管理者か API のアプリの持ち主（認証アプリ自身の API は管理者だけ）、`system` | `not_allowed` | `app_id`・`api_id`・`scope`・`mode`。`system` が許したときは `grant_policy`（許し方） |
| `grants:revoke` | 許可か申し込みを取り消した。許可はなくなり、ここが最後の記録になる | 許す・断るができる人か、使う側のアプリの持ち主 | `not_allowed` | `app_id`・`api_id`・`scope`・`mode`・`status`（取り消す前） |
| `grants:read` | アプリか API の許可の一覧を見ようとした（断ったときだけ残す） | 本人 | `not_allowed` | |

## グループ（`groups:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `groups:create` | グループを作った（ADR-022 の 2） | 作った人（最初の管理者になる） | | `name` |
| `groups:update` | 名前・説明を変えた（何も変わらなければ残さない） | 管理者かグループの管理者 | `not_allowed` | `before`・`after`（変わった項目だけ。`name`・`description`） |
| `groups:delete` | グループを消した | 管理者かグループの管理者 | `not_allowed` | `name` |
| `groups:add_member`・`groups:remove_member` | メンバーを足した・外した（変わったときだけ）。本人が抜けたときも `groups:remove_member` | 管理者かグループの管理者（抜けたときは本人） | `not_allowed` | `account_id`（足した・外した人） |
| `groups:add_manager`・`groups:remove_manager` | 管理者を足した・管理者から外した（変わったときだけ）。管理者を足すとき、メンバーでなければ `groups:add_member` も残す。管理者をメンバーから外すと、`groups:remove_manager` も残す | 管理者かグループの管理者 | `not_allowed` | `account_id`（足した・外した人） |
| `groups:add_system_user`・`groups:remove_system_user` | システムユーザーをグループに入れた・外した（変わったときだけ。ADR-022 の 4） | 管理者か、グループの管理者（入れるときは、そのシステムユーザーの管理者でもある人）。外すときは、そのシステムユーザーの管理者も | `not_allowed` | `system_user_id` |
| `groups:read` | グループに入っていない人が、グループを見ようとした（断ったときだけ残す。見たことは残さない） | 本人 | `not_allowed` | |

- グループの操作では、権限がグループの管理者・メンバーで決まるので、グループがあるかを先に確かめる（ないグループは、権限がなくても 404 で、記録しない）。

## 秘密の項目（`secrets:`）

秘密の値は、どの記録にも残さない（ADR-016 の 10）。

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `secrets:create` | 秘密の項目を登録した（ADR-016 の 6）。断ったときは、対象が登録しようとしたグループ（`groups/<group-…>`）。ないグループは 404 で、記録しない | 管理者かグループのメンバー | `not_allowed` | `group_id`・`kind`・`name`・`usage` |
| `secrets:replace` | 秘密を差し替えた（新しい版。ADR-016 の 6） | 管理者か、持ち主のグループのメンバー | `not_allowed` | `version`（新しい版） |
| `secrets:rotate` | 認証アプリが、接続先と項目の秘密を入れ替えた（ADR-016 の 9）。失敗も残す。同じ人の失敗が続くときは、接続先を変えながら社内のネットワークを調べていないかを、`downstream` で確かめる | 管理者か、持ち主のグループのメンバー | `not_allowed`・`unreachable`（接続先につながらない）・`sign_in_refused`（接続先がサインインを断った）・`change_refused`（接続先が変更を断った、または結果が分からない）・`not_stored`（接続先では変わったが、項目に入れられなかった。もう一度入れ替えると続きから行う） | `downstream`（接続先のホスト名とポート）。成功のとき `version`（新しい版） |
| `secrets:update` | 使い方を変えた（変わったときだけ。ADR-016 の 5） | 管理者か、持ち主のグループの管理者 | `not_allowed` | `before`・`after`（`usage`） |
| `secrets:suspend`・`secrets:resume` | 項目を停止した・再開した（変わったときだけ。ADR-016 の 2）。グループのただ 1 人の管理者を強制で無効・削除したときも、そのグループの項目をすべて `secrets:suspend` で止める（ADR-016 の 4） | 管理者か、持ち主のグループの管理者。強制で止めたときは、強制した管理者 | `not_allowed` | |
| `secrets:delete` | 項目を、秘密のすべての版と共有ごと削除した | 管理者か、持ち主のグループの管理者 | `not_allowed` | `group_id`・`name` |
| `secrets:share` | 項目をほかのグループに共有した、または共有の期限を変えた（変わったときだけ。ADR-016 の 7） | 管理者か、持ち主のグループの管理者 | `not_allowed` | `group_id`（共有したグループ）・`expires_at`（なければ null） |
| `secrets:unshare` | 項目の共有を外した | 管理者か、持ち主のグループの管理者か、共有されたグループの管理者 | `not_allowed` | `group_id` |
| `secrets:take_out` | システムユーザーが秘密を取り出した（ADR-016 の 8）。断ったときも残す。秘密の値は残さない。スコープ（`secrets:read`）がないトークンで断ったときも、この名前で残す。条件で選ぶ取り出しで、合う項目がない・2 つ以上あるときは残さない（項目が決まらない）。グループに入っていないシステムユーザーを条件で選ぶ取り出しで断ったときは、対象を残さない | システムユーザー | `not_allowed` | `version`（取り出した版）・`group_id`（使ったグループ） |
| `secrets:read` | 持ち主のグループにも、共有されたグループにも入っていない人が、項目を見ようとした（断ったときだけ残す。見たことは残さない） | 本人 | `not_allowed` | |

## 監査ログ（`audit_events:`）

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `audit_events:export` | 管理者の画面から CSV に書き出した | 管理者 | | 絞り込みの条件（`from`・`to`・`actor_type`・`actor_id`・`action`・`target_type`・`target_id`・`result`・`app_id` のうち指定したもの）と、書き出した件数（`count`） |
| `audit_events:list` | 管理者でない人が一覧を見ようとした（断ったときだけ残す。管理者が見たことは残さない） | 本人 | `not_allowed` | |

## 権限がなく断った操作（`denied`）

権限がなく 403 で断った操作は、上の操作の名前で、`result` を `denied`、`reason` を `not_allowed` にして残す。

- 例外は `system_user_tokens:issue` と `user_tokens:issue`。答えは 400（RFC 6749 の 5.2）で、ユースケースが自分で記録する。
- 記録するのは、エラーを HTTP に変換する共通の処理（`platform/httpx` の `WriteError`）。ユースケースは、権限がないエラーを `audit.Deny` で包んで返すだけで、自分では記録しない。
- `target` は、断った時点で分かっているもの（リクエストの ID）。まだない対象（作成）は空。システムユーザーの作成では、`details` に `app_id` を入れる。組織への割り当てでは、`details` に `organization_id` を入れる。グループのメンバー・管理者の出し入れと、アプリの持ち主の出し入れでは、`details` に `account_id` を、グループのシステムユーザーの出し入れでは `system_user_id` を入れる。API の作成では、`details` に `app_id` を入れる。
- 断った時点で、対象があるかどうかは確かめていない（存在しない ID でも、権限がなければ断って残す）。
- 上の一覧にない操作で、断ったときだけ残すもの：

| 操作 | いつ | actor | 失敗の理由（`reason`） | `details` |
| --- | --- | --- | --- | --- |
| `sessions:list_all` | 全員のセッションの一覧を、管理者でない人が見ようとした（断ったときだけ残す。見たことは残さない） | 本人 | `not_allowed` | |
| `users:read`・`organizations:read`・`sites:read` | アクセストークンのスコープが足りない（`/api/users`・`/api/organizations`・`/api/sites` の GET） | そのシステムユーザー | `not_allowed` | `scope`（トークンのスコープ） |

- 権限ではない 403 は残さない：認証がない（`Not authenticated`）、ユーザー情報がまだ登録されていない（他アプリ用のトークン）。認証なしの呼び出しは、監査ログでなくリクエストのログの `credentials` で見る（ADR-012）。
- 新しく権限で断るエラーは、名前を `ErrNotAllowed…` で始め、ユースケースで `audit.Deny` を使う。守っていないとテスト（`internal/archtest` の `TestRefusalsAreRecorded`）が落ちる。

## 記録しないもの

- トークンの更新（`/api/auth/refresh`）と、他アプリ用のトークンの発行・更新（`/api/tokens`・`/api/tokens/refresh`）。サインインの記録に含める。
- 起動時に管理者を用意する処理（`APP_ADMIN_EMAIL`）。人の操作ではない。
- 失敗のうち、推測で当てられないもの（パスワード設定用のリンクやトークンが違う）。検証コード（6 桁）とパスワードの失敗は残す。
