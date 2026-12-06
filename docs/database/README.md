# データベース

Go 版は、Python 版（[IT-TEPPEN/authentication](https://github.com/IT-TEPPEN/authentication) の `auth-api`）とは別の、
新しいスキーマを使う。切り替えるときに、Python 版のデータベースからデータを移す（`server import-legacy`）。

- スキーマ: [`backend/internal/platform/database/migrations/`](../../backend/internal/platform/database/migrations/)
- データ移行: [`backend/internal/legacy/`](../../backend/internal/legacy/)

## マイグレーション

- `migrations/NNNN_名前.sql` を番号順に適用する。適用済みのものは `schema_migrations` テーブルに記録する
- サーバーの起動時に、未適用のものを自動で適用する。`server migrate`（`make migrate`）で、適用だけを行うこともできる
- 全体を 1 つのトランザクションで適用するので、途中で失敗しても何も変わらない。複数のサーバーが同時に起動しても、ロックで 1 つずつ適用する
- データベースに、そのバージョンが知らないマイグレーションが適用済みの場合は（新しいバージョンから古いバージョンに戻したときなど）、起動しない。
  ただし、知らないマイグレーションのすべてが、そのバージョンの知っているマイグレーションを `rollback-to` に書いていれば、起動する（1 つ前の版への切り戻し。[ADR-014](../../adr/014-rollback-to-previous-version.md)）
- **新しいマイグレーションには、1 つ前の版の最後のマイグレーションを `-- rollback-to: NNNN_名前` で書く。** 前の版がこのマイグレーションのままで動くように書く（列は既定値付きか NULL 可で足す、消す・名前を変えるのは次の版、など。ADR-014 の 3）。書かないのは、前の版に戻せない版だけ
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

## データ移行（`server import-legacy`）

```bash
# 移行先（Go 版）は DB_PG_* または DATABASE_URL、移行元（Python 版）は LEGACY_DATABASE_URL
export DATABASE_URL=postgres://user:pass@new-db:5432/auth
export LEGACY_DATABASE_URL=postgres://user:pass@old-db:5432/auth

server import-legacy -dry-run   # 最後まで実行して、書き込みを取り消す（件数の確認）
server import-legacy            # 本番の移行
```

- 移行先は、マイグレーション済みで空のデータベースにする（空でなければ何もしない）
  - `server import-legacy` は、マイグレーションを適用してから移行する。**`LEGACY_DATABASE_URL` を設定せずに、移行の前に Go 版のサーバーを起動しない**（起動時に管理者のアカウントを作るため、移行先が空でなくなる）
- 移行元は 0.0.12 以降の Python 版。0.0.12（本番で動いている版）にはシステムユーザーのテーブル（`system_users`・`system_user_versions`・`system_user_current_versions`・`system_user_access_keys`・`expired_system_user_access_keys`・`temporary_tokens`）がない。そのときは、システムユーザー・アクセスキー・一時トークンを 0 件として扱い、表示に「移行元にテーブルがない」と出す。ほかのテーブルは 0.0.12 と 0.0.18 で同じ
- 移行元は 1 つのスナップショットとして読む。移行先は 1 つのトランザクションで書くので、途中で失敗しても何も書き込まない
- テーブルごとに、移行元の件数・移した件数・移さなかった件数（理由ごと）を表示し、合わないときは失敗にする
- 移した ID の続きから採番する

### 起動時の自動移行（`LEGACY_DATABASE_URL`）

サーバー（`server`）は、`LEGACY_DATABASE_URL` が設定されていて、自分のデータベースが空なら、起動時に `import-legacy` と同じ移行をしてから動き始める。

- 移行は、管理者のアカウントを作る前に行う
- 移行先が空でなければ（移行済み、または Go 版で使い始めている）何もせず、そのことをログに出して起動する。再起動しても二重には移さない
- 複数のサーバーが同時に起動しても、ロックで 1 台だけが移す。ほかのサーバーは、その移行が終わるのを待ってから「移行済み」として起動する
- 移行に失敗したら、何も書き込まずに、サーバーは起動しない（エラーで終わる）。空のデータベースで動き始めることはない
- 移行元は読むだけで、変更しない
- 移行が済んだら `LEGACY_DATABASE_URL` は外してよい（残しても何もしない）

### 切り替えの手順

社内の ECS へのデプロイ（ECR・タスク定義・ALB を含む）は [deployment.md](../deployment.md)。ここでは、データベースまわりの流れだけを書く。

1. 新しい PostgreSQL（空）を用意する
2. 事前の確認：本番の Python 版のデータベースのコピー（または本番そのもの。読むだけ）に対して `server import-legacy -dry-run` を実行し、件数と移さない行を確認する
3. Python 版（auth-back と auth-front）を止める。止めたあとに書かれたデータは移らないので、止めてから進める
4. Go 版を `DATABASE_URL`（または `DB_PG_*`）に新しいデータベース、`LEGACY_DATABASE_URL` に Python 版のデータベースを設定して起動する。起動時に移行する（手動で移すなら、先に `server import-legacy` を実行してから、`LEGACY_DATABASE_URL` なしで起動する）
5. ログに「Python 版のデータを移しました」と件数が出て、ヘルスチェック（`/api/health-check`）が通ることを確かめる
6. ALB の振り分けを、すべて Go 版（ポート 8000）に向ける。`/api` とそれ以外で分ける必要はない
7. 問題があれば、Python 版を起動して ALB を戻す。Python 版のデータベースは変更しないので、そのまま戻せる。ただし、切り替え後に Go 版に書き込まれたデータは戻らない

切り替えの前後で、ブラウザのログイン状態、他アプリが持っているトークン、パスワードはそのまま使える（`scripts/legacy_import_check.py` で確かめている）。

## テスト

| テスト | 内容 |
| --- | --- |
| `go test -tags integration ./...`（`make test-integration`） | PostgreSQL と Python 版のイメージで、マイグレーションとデータ移行を確かめる。ログに秘密が出ないこと（`cmd/server`）も確かめる。移行元は Python 版の Alembic で作り、代表的なデータを入れる |
| `scripts/legacy_import_check.py` | Python 版の API で実際にデータを作り、移せることを確かめる（ID の形式や日時の文字列など、Python 版が実際に保存する形で確かめるため）。移した後に Go 版を起動し、移行前のパスワード・ブラウザのトークン・他アプリのトークンがそのまま使えることも確かめる。CI では 0.0.12（本番）と 0.0.18 の両方で実行する |

どちらも CI の Backend ワークフローで実行する。
