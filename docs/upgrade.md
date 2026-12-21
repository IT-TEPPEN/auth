# 版の更新と切り戻し（1.0.1 以降）

Go 版の版を上げる手順と、1 つ前の版に戻す手順。
切り戻しで何を保証するかは [ADR-014](../adr/014-rollback-to-previous-version.md)。

## 更新する

1. **リリースノートを読む**。下の「版ごとの注意」も確かめる
2. **マイナー以上なら、RDS のスナップショットを取る**（パッチにはマイグレーションがない）
3. **タスク定義のイメージを、版を固定して変える**（`auth:1.2.0`。`1` や `1.2` は、タスクが入れ替わるだけで中身が変わるので使わない）
4. **ECS のサービスを更新する**。サーバーは起動時にマイグレーションを適用し、終わってから応答を始める。ヘルスチェックの猶予期間（今は 300 秒）はそのままにする
5. **ログを確かめる**：`マイグレーション: 今回適用 N 件` と `Starting server on port 8000`

マイグレーションに失敗したときは、データベースは何も変わらずにサーバーが終わる。ログの理由を見て対処するか、前の版に戻す（前の版はそのまま動く）。

## 1 つ前の版に戻す（1.2.0 以降）

**タスク定義のイメージを 1 つ前の版に戻して、サービスを更新する。** データベースには何もしない。

- 戻したあとも、更新の前後に書いたデータと、サインインした状態は残る
- 新しい版で足した機能は、戻している間は止まる。リリースノートの「戻すと止まる機能」を確かめる
- もう一度上げるときは、ふつうに更新する
- 戻せるのは 1 つ前の版まで。2 つ以上前の版は起動しない（ログに「このバージョンには戻せません」と出る）。そのときは 1 つ前の版を使うか、スナップショットから戻す
- リリースノートに **「この版は、1 つ前の版に戻せません」** とある版は、スナップショットから戻す。更新のあとに書かれたデータは失われる

この手順は、PR ごととリリースのたびに `scripts/rollback_check.py` で確かめている。手順を変えるときは、スクリプトの `rollback()` も一緒に直す。

## 版ごとの注意

| 版 | 注意 |
| --- | --- |
| 1.1.0 | メールアドレスの大文字と小文字を区別しなくなる。大文字と小文字だけが違うアドレスのアカウントがあると、マイグレーションが止まって起動しない。更新の前に確かめる：`SELECT lower(email), array_agg(email) FROM users GROUP BY lower(email) HAVING count(*) > 1;`（0 行なら問題ない） |
| 1.1.1 | マイグレーションなし |
| 1.2.0 | **1.1.x には、イメージを戻すだけでは戻せない**（1.1.x は切り戻しの仕組みを持たない。ADR-014）。戻すときはスナップショットから戻す。**戻すと、ユーザーの無効化と削除が効かなくなる**：更新のあとに無効にした・削除した操作はスナップショットにないので消え、その人はまたサインインできる。戻したら、その人たちを 1.1.x で止め直す（パスワードを変えるなど）か、すぐに 1.2.0 に上げ直す。1.2.0 の次の版からは、1 つ前に戻せる。`LEGACY_DATABASE_URL` は読まなくなる（タスク定義に残っていても害はないが、外してよい） |
| 1.2.1 | マイグレーションなし。1.2.0 に、イメージを戻すだけで戻せる |
| 1.3.0 | **ログの既定の形が JSON になる**（`LOG_FORMAT` の既定が `text` から `json` に）。CloudWatch Logs Insights で項目ごとに検索できる（例：`filter status >= 500 \| stats count() by route`）。テキストのログを正規表現で検索している手順やメトリクスフィルターがあれば、項目で書き直す。テキストのままにしたい環境は、タスク定義に `LOG_FORMAT=text` を足す。`マイグレーション: 今回適用 N 件` などの文言は、JSON の `msg` に入る。**`/api/audit-events` は、やめる予定になる**（2.0.0 でなくす）。移る先は `/api/v3/audit-events`（ADR-018）。使っているのは監査ログの画面だけで、画面は移してある。ほかに使っている人がいないかは、ログの `deprecated = 1` の行で確かめられる（例：`filter deprecated = 1 \| stats count() by route, actor_id`）。**システムユーザーのアクセストークンは、ユーザーとして通らなくなる**：`GET /api/auth/sign-in-from-token` と Cookie の経路は、システムユーザーのトークンを 401（`UTK201`）で断る（これまでは、宛先が合うと `id` が空のユーザーとして通っていた。ADR-019・ADR-020）。システムユーザーはまだ使われていないので、影響はない。**`APP_ENV` を足した**（`production` が既定。それ以外の値では起動しない）。本番のタスク定義には書かなくてよい。もし `APP_ENV` に別の用途の値を入れていたら、外す |
| 1.3.0 の次の版 | マイグレーション 1 件（0009）。標準形式のトークンの署名の鍵を置く表を 2 つ足す（ADR-021）。まだ何も書き込まず、空のまま。1.3.0 に、イメージを戻すだけで戻せる。**設定を 3 つ足した**（`ISSUER_URL`・`KMS_KEY_ID`・`LOCAL_KMS_KEY`）。今は使っていないので、本番のタスク定義には書かなくてよい。書いたときは起動の時に確かめる：`ISSUER_URL` は https の URL、`KMS_KEY_ID` と `LOCAL_KMS_KEY` は片方だけ、`LOCAL_KMS_KEY` は `APP_ENV=development` のときだけ。合わなければ起動しない。管理者向けに `GET /api/v3/signing-keys`（署名の鍵の一覧）を足した。今は空の一覧を返す。**監査ログの画面の絞り込みが、表の検索バーに変わる**（列を選んで条件を付ける。期間は「以降」「より前」） |
| 1.4.0 の次の版 | **`ISSUER_URL` が必須になる**：設定がないと起動しない。更新の前に、本番のタスク定義に `ISSUER_URL`（認証アプリの公開 URL。https で、クエリ・フラグメント・末尾の `/` なし。例：`https://auth.example.com`）を足す。今のトークン（旧形式。`iss` は `JWT_ISS`）は変わらない。1.4.0 も `ISSUER_URL` を読めるので、足したまま 1.4.0 に戻せる。マイグレーション 3 件（0010〜0012）。アプリと持ち主の表と、アプリの API（トークンの受け手）の表を足す（0010。ADR-025・ADR-026）。API の識別子は保存せず、`ISSUER_URL` と ID から組み立てる。**起動のときに認証アプリ自身の API（識別子は `<ISSUER_URL>/api`）を登録する**（監査ログに `apis:create`、actor は `system`。コードのスコープが変わったときは `apis:update`）。登録できないときはエラーのログを出して起動する。アプリ（`/api/v3/apps`）と、アプリの API の作成（`POST /api/v3/apis`。識別子は `<ISSUER_URL>/apis/<API の ID>`）と変更（`PATCH /api/v3/apis/{id}`）を足した。アプリの持ち主と管理者が使える。画面は、アカウントメニューの「アプリ」（`/apps`。持ち主が、アプリ・持ち主・API を変える）。管理者の画面の「API」タブは「アプリ」タブ（すべてのアプリと持ち主・API、認証アプリ自身の API の一覧）に変えた。監査ログに `apps:create`・`apps:update`・`apps:add_owner`・`apps:remove_owner`・`apps:read`（断ったときだけ）が増える。アプリが API のスコープを使う申し込みと許可（`/api/v3/apps/{id}/grants`・`/api/v3/apis/{id}/grants`・`/api/v3/grants/{id}`。ADR-026 の 3）を足した（0010 に `grants` の表）。アプリの持ち主が申し込み、API を持つアプリの持ち主が許す・断る・取り消す。認証アプリ自身の API は、`users:read`・`organizations:read` を管理者が許し、`sites:read`・`own-organization:read`（足した。自分の所属組織とそのメンバー）は申し込むと許される（監査ログの actor は `system`）。アプリの API も、スコープごとに許し方（`grant_policy`。許してから使う `after_approval` か、申し込むと許す `on_request`）を持ち主が選べる。まだトークンには使わない。許可か申し込みのあるスコープは、API から外せない（`UAP009`）。画面は、アプリの画面の「使う API」（申し込む・取り消す）と「API を使うアプリ」（許す・断る・取り消す）、管理者の画面の「アプリ」タブの「認証アプリ自身の API の申し込み」。監査ログに `grants:request`・`grants:approve`・`grants:reject`・`grants:revoke`・`grants:read`（断ったときだけ）が増える。アプリの承認（ADR-026 の 8）を足した（0010 に `app_approvals`・`app_registrations` の表）。アプリが鍵で署名して `POST /oauth2/device_authorization` で申し込み、管理者が確認コードで承認する・断る（`/api/v3/app-registrations/{user_code}`。承認を外すのは `DELETE /api/v3/apps/{id}/approval`）。アプリは `POST /oauth2/device_authorization/status` で結果を問い合わせる。確認の URL は `ISSUER_URL` の `/admin/apps`。画面は、管理者の画面の「アプリ」タブの「アプリの承認」と、アプリの画面の「承認」。監査ログに `apps:approve`・`apps:reject_registration`・`apps:withdraw_approval`・`apps:read_registration`（断ったときだけ）が増える。まだトークンには使わない。スコープの許し方に `on_request_by_approved_app`（承認したアプリには申し込むと許す）を足した。承認したアプリが申し込むとすぐ許し、承認を外すと、それで許した許可は止まる（許可の本文の `in_effect` が `false`）。許可の本文に `approved_by_policy`・`in_effect` を足した。1.4.0 に、イメージを戻すだけで戻せる（1.4.0 は表を読まない）。**古いシステムユーザーの機能をなくす**：`/api/v2/system-users`（アクセスキーを含む）・`POST /api/v2/tokens`・`POST /api/v2/temporary-tokens` と、開発者メニューの画面（`/developer-menu`）をなくした（呼ぶと 404 か 405）。1.4.0 では画面へのリンクがなく、認証アプリも Bearer を受け付けないので、使っている人はいないはず。確かめるなら、更新の前に 1.4.0 のログで `/api/v2/` の行を探す（例：`filter route like "/api/v2/" \| stats count() by route`）。fastauth の `AuthClientV2` もなくした。代わりに、アプリが持つシステムユーザー（`/api/v3/system-users`。ADR-026）を足した。作れるのは、承認したアプリの持ち主だけ。まだトークンは取れない。画面は、アプリの画面の「システムユーザー」タブと、アカウントメニューの「自分のシステムユーザー」。0010 に表を 2 つ足す（`app_system_users`・`app_system_user_managers`）。古い表は読み書きしなくなるが、1.4.0 に戻せるよう残す（戻すと、古いシステムユーザーが 1.4.0 にそのまま見え、新しいものは見えない）。ユーザーの無効化・削除で断ったときに返す `system_users` の項目が `id`・`app_id`・`name` になる（`username` はなくなる）。監査ログの `system_users:create` の `details` は `app_id`・`name` になり、`access_keys:*` は出なくなる。**`KMS_KEY_ID`（か `LOCAL_KMS_KEY`）を設定すると、標準形式の署名の鍵を作り始める**：起動時と 1 分ごとに確かめ、最初の起動で 2 本作る（監査ログに `signing_keys:create`、actor は `system`）。まだ鍵を使う機能はないので、本番では設定しなくてよい。設定するなら、先に KMS の鍵とタスクロールの権限（`kms:GenerateDataKey`・`kms:Decrypt`）を用意する。用意できないときはエラーのログを出して起動する。戻すときは、イメージを戻すだけでよい（前の版は作った鍵を読まない）。管理者向けに、鍵の失効（`POST /api/v3/signing-keys/{kid}/revoke`）と今すぐの入れ替え（`POST /api/v3/signing-keys/rotate`）を足した。監査ログに `signing_keys:revoke`・`signing_keys:rotate` が増える。**設定 `ALLOW_HTTP_URLS` を足した**：`true` で、本番でも `ISSUER_URL` と API の識別子に http を許す。書かなければ今までどおり https だけ。**設定を 2 つ足した**（`SECRETS_ENABLED`・`SECRETS_KMS_KEY_ID`。秘密の保管サービスとグループ。作っている途中なので、設定しなくてよい）。設定したときは起動の時に確かめる：`SECRETS_ENABLED=true` なら `SECRETS_KMS_KEY_ID`（開発では `LOCAL_KMS_KEY` でもよい）が要る、`SECRETS_KMS_KEY_ID` は `KMS_KEY_ID` と別の値、`LOCAL_KMS_KEY` とは片方だけ。合わなければ起動しない。秘密の保管サービスの表を 2 つ足す（`secret_items`・`secret_item_versions`。0011。ADR-016）。まだ何も書き込まず、空のまま。グループの表を 3 つ足す（`groups`・`group_members`・`group_system_users`。0012。ADR-022）。`SECRETS_ENABLED=true` のときだけ、グループの API（`/api/v3/groups`）を出す。監査ログに `groups:create`・`groups:update`・`groups:delete`・`groups:read`（断ったときだけ）・`groups:add_member`・`groups:remove_member`・`groups:add_manager`・`groups:remove_manager`・`groups:add_system_user`・`groups:remove_system_user` が増える。**標準形式の署名の鍵の公開鍵を `GET /.well-known/jwks.json` で返す**（`Cache-Control: public, max-age=3600`。鍵がまだなければ空の一覧）。**設定 `OIDC_ENABLED` を足した**（OIDC のシングルサインオン。作っている途中なので、設定しなくてよい）。`true` のときだけ `GET /.well-known/openid-configuration` を返す |
