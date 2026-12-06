# 社内環境へのデプロイ（Python 版 0.0.12 から Go 版 1.0.x への切り替え）

> **記録です。** 切り替えは終わりました。データの移行（`import-legacy`・`LEGACY_DATABASE_URL`）は 1.2.0 で外したので、この手順は 1.1 系までの版でしか使えません。

本番の Python 版（ECS の auth-back 0.0.12 と auth-front 0.0.12）を、Go 版 `iteppen/auth:1.0.x` の 1 つのコンテナに切り替える手順。
デプロイする版は、GitHub の [Releases](https://github.com/IT-TEPPEN/auth/releases) にある 1.0 系の最新（`1.0.0` には画面の不具合があるので、`1.0.1` 以降を使う）。以下では `VERSION` に入れて使う。
データベースは新しく用意し、Python 版のデータベースから移す。Python 版のデータベースは読むだけで変更しないので、問題があれば戻せる。

```
今                                         切り替え後
ALB ─ /api/* ─→ auth-back (8000) ─→ 旧 DB      ALB ─ すべて ─→ auth (8000) ─→ 新 DB
    └ その他 ─→ auth-front (3000)                                 └ 起動時に 1 回だけ、旧 DB を読んで移す
```

`<...>` は環境に合わせて置き換える。AWS CLI の例を載せるが、コンソールで同じことをしてもよい。

## 全体の流れ

| いつ | 作業 | 止まるか |
| --- | --- | --- |
| 事前 | 1. イメージを ECR に入れる | 止まらない |
| 事前 | 2. 新しいデータベースと、旧 DB を読むだけのユーザーを用意する | 止まらない |
| 事前 | 3. タスク定義とターゲットグループを用意する | 止まらない |
| 事前 | 4. 移行の試し実行（`-dry-run`）で件数を確かめる | 止まらない |
| 当日 | 5. Python 版を止め、Go 版を起動する（起動時にデータを移す） | **止まる（数分）** |
| 当日 | 6. 動作を確かめ、ALB を Go 版に向ける | |
| 後日 | 7. 後片付け | |

## 1. イメージを ECR に入れる

Docker Hub の `iteppen/auth:<VERSION>` を、そのまま ECR にコピーする。イメージは amd64 用だけなので、タスクは X86_64 で動かす（Fargate の ARM64 では動かない）。

```bash
VERSION=<デプロイする版。例: 1.0.1>
REGISTRY=<アカウント ID>.dkr.ecr.<リージョン>.amazonaws.com
REPO=auth   # 新しく作る。auth-back とは別にする

aws ecr create-repository --repository-name "$REPO"          # 初回だけ
aws ecr get-login-password | docker login --username AWS --password-stdin "$REGISTRY"

# 中身をそのままコピーする（ビルドし直さない）
docker buildx imagetools create --tag "$REGISTRY/$REPO:$VERSION" "iteppen/auth:$VERSION"
```

`docker buildx` がなければ、`docker pull --platform linux/amd64 iteppen/auth:$VERSION` → `docker tag` → `docker push` でもよい。

ECR に入れると digest が Docker Hub と変わることがある。中身がその版であることは、ラベルで確かめる。

```bash
docker pull "$REGISTRY/$REPO:$VERSION"
docker inspect --format '{{json .Config.Labels}}' "$REGISTRY/$REPO:$VERSION"
# "org.opencontainers.image.version" が $VERSION で、
# "org.opencontainers.image.revision" が、GitHub の Releases でその版のタグが指すコミットと同じであること
```

## 2. 新しいデータベースと、旧 DB を読むだけのユーザー

**新しいデータベース**：空の PostgreSQL のデータベースを用意する。旧 DB と同じ RDS インスタンスに別の名前で作っても、別のインスタンスでもよい（PostgreSQL 16 で確かめている）。テーブルは Go 版が起動時に作るので、空のままでよい。

```sql
-- 例: 同じインスタンスに作るとき
CREATE DATABASE auth_go;
CREATE USER auth_go WITH PASSWORD '<パスワード>';
ALTER DATABASE auth_go OWNER TO auth_go;
```

**旧 DB を読むだけのユーザー**：移行は旧 DB を読むだけなので、読み取り専用のユーザーを使う（誤って書き込む余地をなくす）。

```sql
-- 旧 DB で
CREATE USER auth_legacy_reader WITH PASSWORD '<パスワード>';
GRANT CONNECT ON DATABASE <旧 DB 名> TO auth_legacy_reader;
GRANT USAGE ON SCHEMA public TO auth_legacy_reader;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO auth_legacy_reader;
```

旧 DB が 0.0.12 の状態であることを確かめておく（`60cf9bceba08` なら、テストしたものと同じ）。

```sql
SELECT version_num FROM alembic_version;
```

大文字と小文字だけが違うメールアドレスのアカウントがないことも確かめる。Go 版（1.1.0 以降）は同じアドレスとして扱うので、あると移行が止まる（アドレスを示すエラーになる）。

```sql
SELECT lower(email), array_agg(email), array_agg(id)
  FROM authentications GROUP BY lower(email) HAVING count(*) > 1;
```

結果が 0 行なら問題ない。行があれば、どちらのアカウントを残すか利用者と決め、片方のアドレスを変えて（または片方を削除して）から移行する。

## 3. タスク定義とターゲットグループ

### タスク定義（新しく作る）

auth-back のタスク定義をもとに作ると楽だが、**データベースの設定は必ず新しい DB に変える**。
Go 版は `DB_PG_HOST` が設定されていると `DB_PG_*` を使い、`DATABASE_URL` より優先する。auth-back の `DB_PG_*` をそのまま残すと、旧 DB に接続してしまう（旧 DB は壊れないが、テーブルの作成に失敗して起動しない）。

| 項目 | 値 |
| --- | --- |
| イメージ | `<REGISTRY>/auth:<VERSION>` |
| ポート | 8000 |
| CPU アーキテクチャ | X86_64 |
| ヘルスチェック（任意） | `["CMD", "wget", "-q", "-O", "/dev/null", "http://localhost:8000/api/health-check"]`（ALB のヘルスチェックだけでもよい） |

環境変数（名前は Python 版と同じ）：

| 環境変数 | 値 | 備考 |
| --- | --- | --- |
| `DB_PG_HOST` `DB_PG_USER` `DB_PG_PASSWORD` `DB_PG_NAME` | **新しい DB** | `DB_PG_HOST` は `host:port` でもよい。代わりに `DATABASE_URL`（`postgres://user:pass@host:5432/auth_go`）でもよい |
| `LEGACY_DATABASE_URL` | `postgres://auth_legacy_reader:<パスワード>@<旧 DB のホスト>:5432/<旧 DB 名>` | **旧 DB（読むだけのユーザー）**。起動時の移行に使う。パスワードを含むので Secrets Manager か SSM パラメータストアから渡す。パスワードに記号（`@` `:` `/` `#` `%` など）があれば URL エンコードする（下の「接続文字列の注意」） |
| `JWT_ISS` | **auth-back と同じ値** | 変えると、発行済みのトークンや連携アプリとの約束がずれる |
| `APP_ADMIN_EMAIL` `APP_ADMIN_PASSWORD` | auth-back と同じ | 管理者は移したデータにあるので、新しくは作られない |
| `AP_HOST` `MAIL_FROM` `SMTP_HOST` `ADMIN_MAILING_LIST` | auth-back と同じ | メールの送信とリンク |
| `APP_NAME` `SMTP_PORT` `ACCESS_TOKEN_LIMIT` `REFRESH_TOKEN_LIMIT` `SECRET_KEY_LIFESPAN` | auth-back で設定していれば同じ値。**設定していなければ不要** | 設定しないときは Python 版と同じ既定値になる（下の表） |
| `LOG_LEVEL` | 不要 | Go 版は読まない（あっても害はない） |

設定しないときの既定値（Python 版 0.0.12 と同じ）：

| 環境変数 | 既定値 | 意味 |
| --- | --- | --- |
| `APP_NAME` | `共通認証アプリ` | メールの件名の頭に付く名前 |
| `SMTP_PORT` | `25` | メール送信のポート |
| `ACCESS_TOKEN_LIMIT` | `60`（分） | アクセストークンの期限 |
| `REFRESH_TOKEN_LIMIT` | `10080`（分、7 日） | リフレッシュトークンの期限 |
| `SECRET_KEY_LIFESPAN` | `1440`（分、1 日） | トークンに署名する鍵を作り直す間隔 |

新しく使える設定（なくても Python 版と同じ動きになる）：`ALLOWED_APPLICATION_HOSTS`（トークンを渡してよい他アプリ）、`CORS_ALLOWED_ORIGINS`、`SMTP_TLS_VERIFY`、`LOG_FORMAT`（ログの形。`text` が既定、`json` にすると CloudWatch Logs Insights で項目ごとに検索できる。1.2.0 から）。

#### 接続文字列の注意

- `LEGACY_DATABASE_URL`・`DATABASE_URL` のパスワードに記号があるときは、URL エンコードする（例: `p@ss/word` → `p%40ss%2Fword`）。エンコードしないと、接続先を読み違えて起動しない。`DB_PG_PASSWORD` はそのままでよい
- RDS で SSL が必須（`rds.force_ssl`）でも、そのままつながる（既定で SSL を試す）。証明書まで確かめたいときは、URL の末尾に `?sslmode=verify-full` を付け、RDS の CA 証明書を用意する

#### 権限とネットワーク

| 確かめること | 理由 |
| --- | --- |
| タスクのセキュリティグループから、**新しい DB と旧 DB の両方**の 5432 番に接続できる | 起動時に旧 DB を読む。旧 DB の受け入れ側（セキュリティグループ）に、Go 版のタスクからの接続を許可する |
| ALB のセキュリティグループから、タスクの **8000 番**に接続できる | auth-front は 3000 番だったので、そのままでは通らないことがある |
| タスクから SMTP サーバーに接続できる | パスワード再設定などのメール。auth-back と同じ |
| タスク実行ロールが、使う Secrets Manager・SSM パラメータを読める（`secretsmanager:GetSecretValue` や `ssm:GetParameters`、暗号化に使う KMS キーの `kms:Decrypt`） | 読めないと、タスクが起動前に失敗する |
| タスク実行ロールが ECR の新しいリポジトリ（`auth`）から pull できる | auth-back のロールを使い回すなら、リポジトリ名で絞っていないか確かめる |

### ターゲットグループ（新しく作る）

| 項目 | 値 |
| --- | --- |
| ポート | 8000 |
| ヘルスチェックのパス | `/api/health-check`（200 を返す） |

ALB のリスナーは当日まで変えない。

### ECS サービス（新しく作る。当日まで台数 0）

タスク定義とターゲットグループをつなげたサービスを、**希望するタスク数 0** で作っておく。

**ヘルスチェックの猶予期間（`healthCheckGracePeriodSeconds`）を 300 秒ほどにする。**
サーバーは、マイグレーションと起動時のデータ移行が終わってから応答を始める。猶予が短いと、移行の途中で「応答しない」とみなされてタスクが止められ、移行が取り消されて最初からやり直しになる（何度も繰り返すこともある）。
移行にかかる時間は、手順 4 の試し実行で分かる（ログの時刻の差）。それより十分長くする。

## 4. 移行の試し実行（事前）

当日と同じ移行を、書き込まずに最後まで実行して、件数と移さない行を確かめる。旧 DB は読むだけ（1 つのスナップショットとして読む）なので、動いている本番に対して実行してよい。気になるなら、旧 DB のスナップショットから復元したコピーに対して実行する。

3 のタスク定義を使い、コマンドを上書きして 1 回だけ実行する。

```bash
aws ecs run-task --cluster <クラスター> --task-definition <Go 版のタスク定義> \
  --launch-type FARGATE --network-configuration '<サービスと同じ設定>' \
  --overrides '{"containerOverrides":[{"name":"<コンテナ名>","command":["import-legacy","-dry-run"]}]}'
```

ログに、テーブルごとの件数が出る（例）：

```
移行先のテーブル                        移行元       移行  移さなかった行
users                           123      123
...
refresh_sessions                 80       75  有効期限がない: 5
system_users                      0        0  移行元にテーブルがない（0.0.12 以前の版）
（ドライランのため、移行先には書き込んでいません）
```

- エラーで終わったら、その内容を見て対処する（当日も同じところで止まる）
- 「移さなかった行」は、期限のないトークンなど、使えない行。どの行が何件か確認しておく
- 試し実行でも、新しい DB にテーブル（マイグレーション）は作られる。データは入らないので、当日の移行には影響しない

## 5. 当日：Python 版を止めて、Go 版を起動する

ここから、ALB を切り替えるまでの数分間、サービスが止まる。事前に利用者へ告知しておく。

1. **Python 版を止める**（止めたあとに書かれたデータは移らないので、必ず止めてから進める）

   ```bash
   aws ecs update-service --cluster <クラスター> --service <auth-back> --desired-count 0
   aws ecs update-service --cluster <クラスター> --service <auth-front> --desired-count 0
   ```

   タスクが 0 になったことを確かめる。

2. **Go 版を起動する**（このときにデータを移す）

   ```bash
   aws ecs update-service --cluster <クラスター> --service <auth> --desired-count 1
   ```

   最初は 1 台で起動する（複数台でも 1 台だけが移すが、ログを追いやすい）。

3. **ログを確かめる**

   - `マイグレーション: 今回適用 4 件`（1.1.0 以降。版によって数は変わる）
   - `データの移行: Python 版のデータを移しました` と、テーブルごとの件数（試し実行と同じ数になっているか）
   - `Starting server on port 8000`

   移行に失敗したときは、新しい DB には何も書き込まずにサーバーが終わる（ECS が再起動を繰り返す）。そのときは台数を 0 に戻し、手順 7 の「戻すとき」で Python 版に戻してから、原因を調べる。

## 6. 当日：動作を確かめ、ALB を Go 版に向ける

1. **ALB を切り替える前に、ターゲットグループのヘルスチェックが healthy になっていることを確かめる**

2. **ALB のリスナーを切り替える**

   - デフォルトのルールの転送先を、Go 版のターゲットグループにする
   - `/api/*` を auth-back に送っていたルールは、削除する（または転送先を Go 版にする）。Go 版は `/api` も画面も 1 つのポートで返す

3. **動作を確かめる**

   | 確かめること | 期待する結果 |
   | --- | --- |
   | ブラウザで認証アプリを開く | 切り替え前にサインインしていた人は、そのままサインインした状態 |
   | 新しくサインインする（既存のパスワード） | サインインできる |
   | 連携アプリを開く | そのまま使える（トークンの更新が通る） |
   | 連携アプリから認証アプリへのサインイン（`/get-tokens`） | 連携アプリに戻る |
   | 管理者メニュー（ユーザー・組織・サイト） | 移したデータが見える |

4. **2 台以上にする**（必要なら）。`LEGACY_DATABASE_URL` が残っていても、新しい DB にデータがあるので移行はしない（ログに「移行済み」と出る）

## 7. 後片付けと、戻すとき

**後片付け**（安定したら）

- タスク定義から `LEGACY_DATABASE_URL` を外す（残っていても何もしないが、旧 DB への接続情報を持たせないため）
- 旧 DB を読むだけのユーザーを削除する
- auth-back・auth-front のサービスと、`/api/*` のルールを削除する
- 旧 DB はしばらく残し、最後にスナップショットを取ってから削除する

**戻すとき**

1. ALB のリスナーを元に戻す（デフォルト → auth-front、`/api/*` → auth-back）
2. auth-back と auth-front の台数を元に戻す
3. Go 版の台数を 0 にする

旧 DB は変更していないので、Python 版はそのまま動く。ただし、切り替え後に Go 版に書き込まれたデータ（新しいユーザー、変更したパスワードなど）は戻らない。

もう一度切り替えるときは、新しい DB を空にしてから（作り直してから）手順 5 をやり直す。データが入ったままだと、移行は「移行済み」として飛ばされる。

## つまずきやすい点（まとめ）

| 症状 | 原因と対処 |
| --- | --- |
| Go 版が起動せず、ログに `relation "users" already exists` などが出る | `DB_PG_*`（または `DATABASE_URL`）が旧 DB を指している。新しい DB に直す。旧 DB は変わっていない |
| ログに「大文字と小文字だけが違うメールアドレスのアカウントがあります」 | 旧 DB に、大文字小文字だけが違うアドレスのアカウントがある（2 の確認）。片方を直してから、新しい DB を空にして手順 5 をやり直す |
| ログに「移行元（LEGACY_DATABASE_URL）に接続できません」 | 旧 DB へのネットワーク（セキュリティグループ）か、接続文字列（パスワードの URL エンコード）を確かめる |
| ログに「移行先にデータがあるため行いません（移行済み）」が、初回の起動で出る | 新しい DB が空ではない。試し実行ではデータは入らないので、別の起動（`LEGACY_DATABASE_URL` なしで起動した、など）で管理者が作られている。新しい DB を作り直して、手順 5 をやり直す |
| タスクが起動と停止を繰り返す | ヘルスチェックの猶予期間が短く、移行の途中で止められている（3 の「ECS サービス」）。またはシークレットを読む権限がない（ECS のイベントに出る） |
| ALB のターゲットが unhealthy のまま | ターゲットグループのポート（8000）とパス（`/api/health-check`）、ALB からタスクへのセキュリティグループを確かめる |
| 画面の見た目が少し違う | 画面は Vite で作り直したもの（URL と動きは同じ）。表の部品のデザインが新しくなっている。不具合ではない |

## 参考

- データの移し方とテーブルの対応：[database/README.md](./database/README.md)
- Python 版との違い：[README の「実装済みの API と、Python 版との違い」](../README.md)
- 切り替えの確認（CI で 0.0.12 と 0.0.18 に対して実行）：`scripts/legacy_import_check.py`
