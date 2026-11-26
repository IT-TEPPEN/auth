# データベース

Go 版は、Python 版（[IT-TEPPEN/authentication](https://github.com/IT-TEPPEN/authentication) の `auth-api`）とは別の、
新しいスキーマを使う。切り替えるときに、Python 版のデータベースからデータを移す（`server import-legacy`）。

- スキーマ: [`backend/internal/platform/database/migrations/`](../../backend/internal/platform/database/migrations/)
- データ移行: [`backend/internal/legacy/`](../../backend/internal/legacy/)

## マイグレーション

- `migrations/NNNN_名前.sql` を番号順に適用する。適用済みのものは `schema_migrations` テーブルに記録する
- サーバーの起動時に、未適用のものを自動で適用する。`server migrate`（`make migrate`）で、適用だけを行うこともできる
- 全体を 1 つのトランザクションで適用するので、途中で失敗しても何も変わらない。複数のサーバーが同時に起動しても、ロックで 1 つずつ適用する
- データベースに、そのバージョンが知らないマイグレーションが適用済みの場合は（新しいバージョンから古いバージョンに戻したときなど）、起動しない
- **適用済みのファイルは書き換えない。** 変更は新しい番号のファイルで足す

## スキーマを作り直した点

| 変更 | 理由 |
| --- | --- |
| `authentications`・`salts`・`users.is_admin` を `users` にまとめ、ユーザー情報（氏名など）を `user_profiles` に分けた | アカウントとユーザー情報の区別を名前で表すため。管理者かどうかはアカウントの属性 |
| パスワードを argon2id で保存する。移したパスワードは、Python 版と同じ方式（salt 付きの SHA-256）のまま保存し、サインインに成功したときに argon2id で保存し直す | SHA-256 を 1 回かけるだけの方式は、総当たりに弱い。移行時に全員のパスワードを再設定しなくて済むようにする |
| パスワード設定用のトークンと、システムユーザーの一時トークンは、値ではなく SHA-256 のハッシュを保存する | データベースが漏れても、トークンを使えないようにする |
| `jwk`・`jwk_secret` と、その有効期限のテーブルを `signing_keys` にまとめた（`purpose` で区別） | 同じ形のテーブルが 4 つあったため |
| システムユーザーの版（`system_user_versions`・`system_user_current_versions`）をやめ、現在の値だけを持つ | 過去の版は API で使っていない |
| JSON（`optional_fields`）に入れていた項目を列にした（説明、作成日時、更新日時、削除日時、アプリケーション URL） | 検索や制約を使えるようにするため |
| 文字数の上限を `varchar(n)` ではなく API の入力チェックで扱う。`email` が 50 文字までしか入らない制約もなくした | 上限を変えるたびにマイグレーションが要らないようにするため |
| 削除フラグ（`delete_flag`）を削除日時（`deleted_at`）にした。使っていなかった `users`・`sites` の削除フラグはなくした | |
| `organization_owners` をなくした | どこからも使っていない |
| 外部キーを足した（システムユーザーの所有者、アクセスキーの作成者、一時トークンのシステムユーザー） | |
| 削除されていない組織で、同じ親の下（最上位どうしを含む）の名前が重ならないことを、部分一意インデックスで守る（`0002`） | 組織体系の集約（ADR-009）が守る決まりの安全網 |
| システムユーザーの名前が重ならないことを、一意インデックスで守る（`0003`。削除したシステムユーザーを含む） | Python 版は保存の前に確かめるだけだった。同時に作られても重複しないようにする |

ID（ユーザー・組織・サイト・システムユーザー・アクセスキーなど）は Python 版の値をそのまま引き継ぐ。
他のシステムが保存している ID も、発行済みのトークンに入っている ID も変わらない。

## Python 版からの対応表

| Go 版 | Python 版 | 移し方 |
| --- | --- | --- |
| `users` | `authentications` + `salts` + `users.is_admin` | `password_hash` は `$legacy-sha256$<salt>$<hash>`。`delete_flag` は使っていないので移さない |
| `user_profiles` | `users` | `belong_organization` → `organization_id` |
| `organizations` | `organizations` | `parent` → `parent_id`。`delete_flag` が立っていれば、`deleted_at` に最後の更新日時を入れる |
| `email_verification_codes` | `validate_email_codes` | 有効期限のない行は移さない |
| `password_tokens` | `reset_tokens` | 値を SHA-256 にする。有効期限のない行は移さない |
| `sign_in_attempts` | `sign_in_trials` | そのまま（連続失敗によるロックの判定を引き継ぐ） |
| `refresh_sessions` | `valid_refresh_tokens` | `usecase` → `audience`、`token_exp` → `expires_at`。ユーザーか有効期限のない行は移さない |
| `signing_keys` | `jwk` + `expired_jwk`（アクセストークン用）、`jwk_secret` + `expired_jwk_secret`（リフレッシュトークン用） | 公開鍵だけを移す（Python 版も秘密鍵は保存していない）ので、発行済みのトークンは切り替え後も検証できる |
| `sites` | `sites` | そのまま |
| `system_users` | `system_users` + 現在の版の `system_user_versions` | `username` → `name`。`optional_fields` の日時とアプリケーション URL を列にする |
| `system_user_access_keys` | `system_user_access_keys` + `expired_system_user_access_keys` | `optional_fields.updated_at`（実際は作成日時）→ `created_at` |
| `temporary_tokens` | `temporary_tokens` | 値を SHA-256 にする。`token_for` → `audience` |

## データ移行（`server import-legacy`）

```bash
# 移行先（Go 版）は DB_PG_* または DATABASE_URL、移行元（Python 版）は LEGACY_DATABASE_URL
export DATABASE_URL=postgres://user:pass@new-db:5432/auth
export LEGACY_DATABASE_URL=postgres://user:pass@old-db:5432/auth

server import-legacy -dry-run   # 最後まで実行して、書き込みを取り消す（件数の確認）
server import-legacy            # 本番の移行
```

- 移行先は、マイグレーション済みで空のデータベースにする（空でなければ何もしない）
  - `server import-legacy` は、マイグレーションを適用してから移行する。**移行の前に Go 版のサーバーを起動しない**（起動時に管理者のアカウントを作るため、移行先が空でなくなる）
- 移行元は 0.0.12 以降の Python 版。0.0.12（本番で動いている版）にはシステムユーザーのテーブル（`system_users`・`system_user_versions`・`system_user_current_versions`・`system_user_access_keys`・`expired_system_user_access_keys`・`temporary_tokens`）がない。そのときは、システムユーザー・アクセスキー・一時トークンを 0 件として扱い、表示に「移行元にテーブルがない」と出す。ほかのテーブルは 0.0.12 と 0.0.18 で同じ
- 移行元は 1 つのスナップショットとして読む。移行先は 1 つのトランザクションで書くので、途中で失敗しても何も書き込まない
- テーブルごとに、移行元の件数・移した件数・移さなかった件数（理由ごと）を表示し、合わないときは失敗にする
- 移した ID の続きから採番する

### 切り替えの手順（案）

1. 新しいインフラに、空の PostgreSQL と Go 版を用意する
2. 本番の Python 版のデータベースに対して `server import-legacy -dry-run` を実行し、件数と移さない行を確認する
3. Python 版を止める（または読み取り専用にする）
4. `server import-legacy` を実行する（Go 版のサーバーはまだ起動しない）
5. Go 版のサーバーを起動し、切り替える。管理者（`APP_ADMIN_EMAIL`）は移したデータにあるので、新しくは作られない
6. 問題があれば Python 版に戻す。Python 版のデータベースは変更しないので、そのまま戻せる。ただし、切り替え後に Go 版に書き込まれたデータは戻らない

## テスト

| テスト | 内容 |
| --- | --- |
| `go test -tags integration ./internal/...`（`make test-integration`） | PostgreSQL と Python 版のイメージで、マイグレーションとデータ移行を確かめる。移行元は Python 版の Alembic で作り、代表的なデータを入れる |
| `scripts/legacy_import_check.py` | Python 版の API で実際にデータを作り、移せることを確かめる（ID の形式や日時の文字列など、Python 版が実際に保存する形で確かめるため）。移した後に Go 版を起動し、移行前のパスワード・ブラウザのトークン・他アプリのトークンがそのまま使えることも確かめる。CI では 0.0.12（本番）と 0.0.18 の両方で実行する |

どちらも CI の Backend ワークフローで実行する。
