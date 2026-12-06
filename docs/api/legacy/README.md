# 現行 API（Python 版）の仕様

Go 版は、現行の Python 版（[IT-TEPPEN/authentication](https://github.com/IT-TEPPEN/authentication) の `auth-api`）と
同じ API を提供することから始める。このディレクトリは、その「同じ」の基準をまとめたもの。

- [`openapi-0.0.16.json`](./openapi-0.0.16.json): 公開済みイメージ `iteppen/auth-back:0.0.16` が出力した OpenAPI（FastAPI の自動生成）。
  0.0.18 と、その後の `s-v1` の `auth-api` も同じ内容を出力する。Go 版は、この内容をそのまま `/openapi.json` で返す（`/docs`・`/redoc` も同じ）
- 動きの正解: `authentication` リポジトリの [`api-tester`](https://github.com/IT-TEPPEN/authentication/tree/s-v1/api-tester)（HTTP だけで外から検証する 206 件のテスト）

OpenAPI はリクエストとレスポンスの形しか表さない。エラーメッセージ、権限、メール送信などの
細かい動きは `api-tester` が正解になる。Go 版は `api-tester` が全部通ることを完了の条件にする。

## エンドポイント一覧

「認証」の列は、必要な認証情報を示す。

- **Cookie**: サインイン時に発行される `access_token` と `refresh_token`（HttpOnly）
- **Bearer**: `Authorization: Bearer <トークン>`
- **Basic**: `Authorization: Basic <アクセスキー>`（システムユーザーのアクセスキーをそのまま渡す。Base64 ではない）
- **なし**: 認証不要

### 共通

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/` | なし | `/docs` にリダイレクト |
| GET | `/api/health-check` | なし | ヘルスチェック。`api-tester` は起動確認にこれを使う |

### 認証（`/api/auth`）

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| POST | `/api/auth/sign-up` | なし | サインアップ（メールアドレスとパスワード）。Cookie を発行 |
| POST | `/api/auth/sign-in` | なし | サインイン。Cookie を発行。3回連続失敗で警告メール、5回でロック |
| GET | `/api/auth/sign-in` | Cookie | サインイン状態（アクセストークンの中身）を返す |
| DELETE | `/api/auth/sign-in` | Cookie | サインアウト。リフレッシュトークンを無効化 |
| POST | `/api/auth/refresh` | Cookie | トークンを再発行 |
| GET | `/api/auth/sign-in-from-token` | Bearer | Bearer トークンでサインイン状態を確認 |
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
| GET | `/api/users` | なし | ユーザー一覧（`user_id` 複数指定、`email`、`only_before_assign` で絞り込み） |
| GET | `/api/users/{id}` | なし | ユーザーの詳細 |
| POST | `/api/users` | Cookie | サインアップ後のユーザー情報（社員番号・氏名など）の登録 |
| PATCH | `/api/users` | Cookie | 自分のユーザー情報の更新 |
| PATCH | `/api/users/{id}/admin/{is_admin}` | Cookie（管理者） | 管理者権限の付与・解除 |

ユーザーと組織の参照 API は、`teppen-fastauth`（`authentication/libs/fastauth`）が認証なしで呼んでいる。
認証を必須にするかは保留中（Python 版でも現状のまま）。

### 組織（`/api/organizations`）

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/api/organizations` | なし | 組織一覧 |
| POST | `/api/organizations` | Cookie（管理者） | 組織を追加 |
| GET | `/api/organizations/{id}` | なし | 組織の詳細（所属ユーザーを含む） |
| DELETE | `/api/organizations/{id}` | Cookie（管理者） | 組織を削除（子組織があると不可） |
| GET | `/api/organizations/{id}/parents` | なし | 最上位から自分自身までの組織 |
| GET | `/api/organizations/{id}/children` | なし | 自分自身と配下のすべての組織 |
| GET | `/api/organizations/{id}/members` | なし | 所属ユーザーの一覧 |
| POST | `/api/organizations/{id}/members` | Cookie（管理者） | ユーザーを所属させる |
| DELETE | `/api/organizations/{id}/members/{user_id}` | Cookie（管理者） | 所属を解除 |

### サイト・OGP

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/api/sites` | Cookie | 連携サイトの一覧 |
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

### システムユーザー（`/api/v2`）

| メソッド | パス | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | `/api/v2/system-users` | Cookie | 一覧（`owner_id`、`is_active`、`is_deleted` で絞り込み） |
| POST | `/api/v2/system-users` | Cookie | 作成 |
| GET / PATCH / DELETE | `/api/v2/system-users/{system_user_id}` | Cookie | 詳細・名前の更新・削除（更新と削除は所有者か管理者） |
| POST / DELETE | `/api/v2/system-users/{system_user_id}/application-urls` | Cookie | アプリケーション URL の追加・削除 |
| GET / POST | `/api/v2/system-users/{system_user_id}/access-keys` | Cookie | アクセスキーの一覧・作成（作成時だけキーの値を返す） |
| GET / PATCH / DELETE | `/api/v2/system-users/{system_user_id}/access-keys/{access_key_id}` | Cookie | アクセスキーの詳細・有効無効の切り替え・削除 |
| POST | `/api/v2/temporary-tokens` | Basic | 一時トークンを発行 |
| POST | `/api/v2/tokens` | Basic / Bearer | `grant_type=access_key`（Basic）または `refresh_token`（Bearer）でトークンを発行 |

`docs/api/v2` の設計書（`authentication` リポジトリ）にある `grant_type=temporary_token` は実装されていない。
実装の動きを正とする。

## エラーの形

FastAPI の形に合わせる。

```json
// 業務エラー（400 / 401 / 403 / 404 / 409）: 先頭にエラーコードが付く
{"detail": "[UTK102] トークンがありません。"}

// 入力チェックのエラー（400）
{"detail": [{"msg": "1文字以上で入力してください。", "name": "username", "type": "string_too_short"}]}

// クエリパラメータの欠落など（422）: FastAPI 標準の形
{"detail": [{"loc": ["query", "url"], "type": "missing", "msg": "Field required", "input": null}]}
```

## 設定（環境変数）

`api-tester` は、次の環境変数を渡して API のコンテナを起動する
（`authentication/api-tester/support/stack.py` の `api_env()`）。Go 版も同じ名前で受け取る。

| 環境変数 | 例 | 用途 |
| --- | --- | --- |
| `APP_ADMIN_EMAIL` / `APP_ADMIN_PASSWORD` | `admin@example.com` | 起動時に作る管理者 |
| `ADMIN_MAILING_LIST` | `admin@example.com` | メール本文に載せる問い合わせ先 |
| `DB_PG_USER` / `DB_PG_PASSWORD` / `DB_PG_HOST` / `DB_PG_NAME` | `user` / `password` / `db` / `testdb` | PostgreSQL の接続先 |
| `ACCESS_TOKEN_LIMIT` | `60` | アクセストークンの有効期限（分） |
| `REFRESH_TOKEN_LIMIT` | `3600` | リフレッシュトークンの有効期限（分） |
| `SECRET_KEY_LIFESPAN` | `3600` | 署名鍵を作り直す間隔（分） |
| `JWT_ALGORITHM` | `RS256` | 署名方式 |
| `JWT_ISS` | `http://api-app:8000` | トークンの `iss` |
| `MAIL_FROM` | `no-reply@example.com` | 送信元メールアドレス |
| `SMTP_HOST` / `SMTP_PORT` | `mail` / `1025` | SMTP サーバー（STARTTLS を使う） |
| `AP_HOST` | `auth.example.com` | メール本文のリンクのホスト名 |
| `APP_NAME` | `共通認証アプリ`（既定値） | メールの件名の先頭に付けるアプリ名 |
| `ALLOWED_APPLICATION_HOSTS` | `app1,app2` | 他アプリ用トークン（`POST /api/tokens`）を発行してよいアプリ（カンマ区切り、大文字小文字は区別しない）。未設定ならすべて（0.0.18 から） |
| `CORS_ALLOWED_ORIGINS` | `https://auth.example.com,https://app1.example.com` | API を呼び出してよいブラウザのオリジン（カンマ区切り、末尾の `/` は除く）。未設定ならすべて（`s-v1` の `auth-api` から。0.0.18 にはまだない） |

API は **ポート 8000** で待ち受ける。

Go 版だけの設定:
- `SMTP_TLS_VERIFY=true` で、STARTTLS のときに SMTP サーバーの証明書を検証する（Python 版は検証しない）。
- `LOG_FORMAT` でログの形を選ぶ。`text`（既定）か `json`。それ以外の値では起動しない（ADR-012）。
