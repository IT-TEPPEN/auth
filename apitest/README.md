# API テスト

認証 API を **HTTP だけで外から検証する** テスト集です。
ほかのアプリ・ライブラリ（`fastauth`、react-auth など）との約束（応答の形、エラーのコードとメッセージ、Cookie、メール）を守れているかを確かめます。

もとは Python 版（IT-TEPPEN/authentication の `api-tester`）の正解の動きを書いたもので、Go 版への移行のときにこちらへ移しました。
今は Go 版がこの約束の基準です。項目の追加はしてよく（比べるときは足された項目を外す。`support/helpers.py` の `original_user_fields` など）、項目の削除や意味の変更はメジャーの変更です（リポジトリの README の「バージョンの付け方」）。
Testcontainers が、テストのたびに次のコンテナを自動で起動・破棄します。

| コンテナ | 役割 |
| --- | --- |
| PostgreSQL 16 | API のデータベース |
| Mailpit | API が送るメールを受け取る。テストは Mailpit の API でメールを読む |
| テスト対象の API | 既定は手元でビルドした `auth:local` |
| 偽の Web サイト | OGP 取得のテストを流すときだけ起動する |

事前に docker-compose で何かを起動しておく必要はありません。

## 実行方法

Docker が動いている環境（DevContainer を含む）で実行します。

```bash
docker build -t auth:local ..   # リポジトリの直下の Dockerfile（Go のサーバーと画面）
cd apitest
pip install -r requirements.txt

pytest            # 全テスト
pytest -n 4       # 4並列（各ワーカーが別々のコンテナ一式を使う）
pytest tests/auth # 一部だけ
```

HTML のレポートが欲しい場合は `pytest --html=report.html --self-contained-html` を使います。

### テスト対象を切り替える

`TARGET_IMAGE` で対象のイメージを指定します（渡している環境変数は `support/stack.py` の `api_env()` を参照）。

```bash
# 公開済みの版
TARGET_IMAGE=iteppen/auth:1.1.0 pytest
```

| 環境変数 | 既定値 | 用途 |
| --- | --- | --- |
| `TARGET_IMAGE` | `auth:local` | テスト対象の API イメージ |
| `POSTGRES_IMAGE` | `postgres:16` | DB のイメージ |
| `MAILPIT_IMAGE` | `axllent/mailpit:v1.27` | メールサーバーのイメージ |
| `FAKE_SITE_IMAGE` | `python:3.12-alpine` | OGP 取得テスト用の偽サイトのイメージ |
| `STARTUP_TIMEOUT_SECONDS` | `120` | API の起動を待つ秒数 |

## テストの書き方

- **テストデータは API で作る。** DB に直接 SQL を入れない。
  `support/api.py` の `AuthApi` に、ユーザー作成（パスワード設定メール経由）、
  サインアップ、組織・サイト・システムユーザー・アクセスキーの作成などの補助関数がある。
- **テストごとに新しいデータを使う。** `user1` / `user2` / `new_user()` は毎回別の
  ユーザーを作るので、他のテストの影響を受けない。件数を確かめるときは
  `owner_id` で絞り込むなど、自分が作ったデータだけを対象にする。
- **メールの中身も検証できる。** `mailbox.wait_for(宛先, 件名)` で届いたメールを待ち、
  `link_code()` や `validation_code()` でコードを取り出せる。
- **外部サイトへのアクセスは偽サイトで再現する。** OGP 取得のテストでは、API と同じ
  ネットワーク上に偽の Web サイト（`support/fake_site.py`、`http://ogp-site/`）を立てる。
- **時間の経過は短い有効期限で再現する。** 例: アクセスキーを `expires_in=1, expires_in_unit="second"` で作る。

### よく使うフィクスチャ

| 名前 | 内容 |
| --- | --- |
| `base_url` / `base_url_v2` | `http://.../api` と `http://.../api/v2` |
| `admin` | 起動時に作られる管理者でサインイン済み（`.session` で requests を使う） |
| `user1`, `user2` | サインイン済みの一般ユーザー（テストごとに新規作成） |
| `new_user()` | 一般ユーザーを好きなだけ作る |
| `anonymous` | サインインしていないクライアント |
| `org_tree` | テストごとに作る組織ツリー（`tests/organization/conftest.py`） |
| `fake_site` | OGP 取得テスト用の偽サイト（`tests/site/conftest.py`） |
| `mailbox` | Mailpit のクライアント |
| `settings` | API に渡した設定値（`jwt_iss` やトークンの有効期限など） |

### 既知の不具合と修正済みの不具合

実装の不具合は、**正しい動きを期待するテスト**として書き、マークを付けます。
どちらも strict な xfail として扱われるので、テスト全体は通ります。

| マーク | 使いどころ | 動き |
| --- | --- | --- |
| `@pytest.mark.known_bug("内容")` | まだ直っていない不具合 | 常に xfail。直ると `XPASS(strict)` で失敗するので、`fixed_in` に付け替える |
| `@pytest.mark.fixed_in("0.0.15", "内容")` | そのバージョンで直した不具合 | `TARGET_IMAGE` のタグがそれより古いバージョンのときだけ xfail。ソースからビルドしたイメージ（タグがバージョン番号でないもの）では通常のテストになる |

`pytest -rx` で一覧を確認できます。CI の既定の対象を修正後のバージョンに上げたら、
`fixed_in` のマークは消して構いません。

名前が `仕様確認_` で始まるテストは、意図した仕様か判断がついていない現状の動きを記録したものです。
