# データベース

Go 版は、Python 版（[IT-TEPPEN/authentication](https://github.com/IT-TEPPEN/authentication) の `auth-api`）とは別の、
新しいスキーマを使う。切り替えのときに、Python 版のデータベースからデータを移した（下の「Python 版からのデータ移行（終了）」）。

- スキーマ: [`backend/internal/platform/database/migrations/`](../../backend/internal/platform/database/migrations/)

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
| メールアドレスの重複を、大文字と小文字を区別せずに一意インデックスで守る（`0004`。`lower(email)`）。サインインの連続失敗も、大文字小文字を区別せずに数える | 大文字小文字だけが違うアドレスは、同じ宛先に届くため。アドレスは入力したまま保存する。大文字小文字だけが違うアカウントがすでにあると、`0004` はアドレスを示して止まる（データの移行も同じ） |
| 監査ログのテーブル `audit_events` を足した（`0005`。ADR-012）。持ち主は `audit` コンテキストで、ほかのコンテキストは `audit` の書き込み口（`cmd/server` でつなぐ）を通して書く。`UPDATE`・`DELETE`・`TRUNCATE` はトリガーで止める（追記だけ）。誰が・何に対しては、外部キーのないテキストで持つ | ユーザーやセッションが消えても、記録は残すため。ID が数字でないもの（システムユーザー、セッションのキー）もあるため |
| `users` に `deactivated_at` を足した（`0006`。ADR-013）。管理者が無効にした日時で、`NULL` なら有効。移したアカウントはすべて有効 | Python 版にはユーザーを止める操作がない。状態を文字列でなく日時で持ち、いつ止めたかも分かるようにする |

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
| `audit_events` | なし | Go 版で新しく作った。移すものはない |

## Python 版からのデータ移行（終了）

切り替えのときは、`server import-legacy` と、起動時の自動移行（`LEGACY_DATABASE_URL`）で、Python 版のデータベースからデータを移した。
本番の切り替えが終わり、Python 版はどこでも動いていないので、1.2.0 で移行の機能とそのテストを外した（`LEGACY_DATABASE_URL` が残っていると、起動時に警告を出すだけで何もしない）。
移した記録として、上の対応表は残す。移したパスワード（`$legacy-sha256$`）は、そのユーザーが次にサインインしたときに argon2id で保存し直すので、そのまま使える。

移行の手順と確かめ方は、1.1 系のこのファイル（タグ `v1.1.1`）と [deployment.md](../deployment.md) を参照。

## テスト

| テスト | 内容 |
| --- | --- |
| `go test -tags integration ./...`（`make test-integration`） | PostgreSQL で、マイグレーションと各コンテキストのリポジトリ・ユースケースを確かめる。ログに秘密が出ないこと（`cmd/server`）も確かめる |

CI の Backend ワークフローで実行する。
