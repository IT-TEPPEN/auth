# バックエンドの構成

[ADR-007](../adr/007-backend-package-structure.md) に沿って、境界づけられたコンテキストを最上位に置き、その中で層を分ける。

```
backend/
├── cmd/server/          組み立て（composition root）。コンテキストどうしをつなぐのはここだけ
│   ├── main.go          各コンテキストを組み立て、HTTP に登録する
│   ├── subjects.go      session のポート（トークンの持ち主の情報）を、account と organization につなぐ
│   ├── organizations.go account のポート（組織の存在と名前）と organization のポート（組織のメンバー）を、互いのユースケースにつなぐ
│   └── systemusers.go   session のポート（システムユーザーの読み取りとアクセスキーの確認）を、systemuser につなぐ
└── internal/
    ├── account/         アカウント: サインアップ、サインイン、ロック、メールアドレス検証、パスワード再設定・変更、ユーザー作成、
    │                    ユーザー情報と管理者権限（/api/users）、組織への割り当て（/api/organizations/{id}/members）
    │   ├── domain/      domain.go（入り口）、internal/: value・model・policy・notification・repository
    │   ├── app/         app.go（入り口）、internal/: port（ハッシュ・通知・トランザクション・ロック）・usecase
    │   ├── infra/       infra.go（入り口）、internal/: postgres・password（argon2id と古い形式のパスワード）・mail
    │   └── httpapi/     httpapi.go（入り口）、internal/: handler（/api/auth のうち account の分、/api/users、組織のメンバー）・errmap（UAU・UUI）
    ├── session/         サインイン状態: トークンの発行・確認・リフレッシュ・サインアウト、JWKS
    │   ├── domain/      domain.go、internal/: value（アカウントの ID・セッションを区別する値・宛先・セッションを特定する組・トークンの持ち主・システムユーザーの持ち主・一時トークンの値）・model（リフレッシュセッション、一時トークン）・claims（トークンの中身と検証のエラー。システムユーザー用を含む）・repository
    │   ├── app/         app.go、internal/: port（トークンの署名、持ち主の情報、公開鍵、セッションの一覧、システムユーザーの読み取り）・usecase
    │   ├── infra/       infra.go、internal/: token（JWT・署名鍵・JWKS）・postgres（リフレッシュセッション、一時トークン）
    │   └── httpapi/     httpapi.go、internal/: handler（サインイン状態・サインアウト・リフレッシュ・他アプリ用トークン（/api/tokens）・システムユーザー用トークン（/api/v2/tokens、/api/v2/temporary-tokens）・JWKS・ミドルウェア）・errmap（UTK、USU203 など）
    ├── organization/    組織: 一覧・詳細・親子・追加・削除（/api/organizations）
    │   ├── domain/      domain.go、internal/: value（ID・名前）・model（集約 Hierarchy と、木の中の組織。ADR-009）・repository
    │   ├── app/         app.go、internal/: port（削除した組織を含む組織名、メンバーの読み取り）・usecase
    │   ├── infra/       infra.go、internal/: postgres
    │   └── httpapi/     httpapi.go、internal/: handler・errmap（UOR）
    ├── site/            連携サイトと OGP（/api/sites、/api/ogp）
    │   ├── domain/      domain.go、internal/: value（ID・正規化した URL・OGP）・model（サイト）・repository
    │   ├── app/         app.go、internal/: port（ページの OGP を読む。登録済みのサイトだけを受け取る）・usecase
    │   ├── infra/       infra.go、internal/: postgres・ogp（HTTP でページを読む）
    │   └── httpapi/     httpapi.go、internal/: handler・errmap（USI）
    ├── systemuser/      システムユーザーとアクセスキー（/api/v2/system-users）
    │   ├── domain/      domain.go、internal/: value（ID・名前・アプリケーション URL・アクセスキーの ID・名前・説明・値・ハッシュ・期限・一覧の絞り込み）・model（集約 SystemUser と、その中のアクセスキー）・repository
    │   ├── app/         app.go、internal/: port（トランザクション）・usecase
    │   ├── infra/       infra.go、internal/: postgres
    │   └── httpapi/     httpapi.go、internal/: handler・errmap（USU）
    ├── audit/           監査ログ（ADR-012）: ほかのコンテキストの書き込み口、一覧と CSV（/api/v3/audit-events）
    ├── platform/        技術的な共通部品（業務の知識は持たない）
    │   ├── config/      設定（環境変数）
    │   ├── database/    接続、マイグレーション（migrations/）、トランザクション
    │   ├── httpx/       ルーターの土台、リクエストの形の確認（FastAPI と同じ 422）、Cookie、エラーの書き出し。
    │   │                Python 版のフレームワーク（FastAPI・Starlette）と同じ答え方（CORS、404・405、末尾の / の転送、本文の読み込み、500、/docs・/openapi.json）
    │   ├── mail/        SMTP でのメール送信
    │   ├── logging/     構造化ログ（log/slog。ADR-012 の 5）
    │   ├── audit/       監査ログの 1 件の形（Event）と、権限がなく断った操作の印（Deny）。ADR-012
    │   ├── principal/   リクエストの利用者（ユーザー・システムユーザー・未サインイン。ADR-019）
    │   ├── kms/         エンベロープ暗号（データ鍵を KMS の鍵で暗号化する。ADR-021 の 5）。コンテキストの infra は Envelope だけを使う
    │   │   ├── local/   開発・テスト用のマスター鍵（KMS の実装。選ぶのは cmd/server だけ）
    │   │   └── awskms/  本番のマスター鍵（AWS KMS。選ぶのは cmd/server だけ）
    │   ├── secret/      乱数とハッシュ（I/O をしない）
    │   ├── derrors/     エラーに操作名を付ける
    │   └── pgtest/      結合テスト用の PostgreSQL（Testcontainers）
    └── archtest/        依存のルールのテスト
```

## 依存のルール

決まりは ADR-007 の 2（依存）と 3（ドメインモデル）。`internal/archtest` が `go test ./...` で確かめる。ここでは、今のコードでどこがつながっているかの例だけを書く。

- session はトークンに氏名や組織を入れるため、`session/app` の `SubjectReader` ポートを持ち、`cmd/server/subjects.go` が account と organization のユースケースでつなぐ
- account のハンドラーは、サインイン後にトークンを発行するため、`account/httpapi` の `SessionStarter` ポートを持ち、session のハンドラーがそれを満たす
- 監査ログは、記録する側の `app` が `AuditLog` のポートを持ち、`cmd/server` が audit の書き込み口をつなぐ

## 層の中

ADR-007 の「1.1 層の中」のとおり（入り口と `internal/`、中の依存の向き）。

## ドメインモデル

作り方の決まりは ADR-007 の 1.1（domain について）と 3。今のコードで、何がどこにあるか：

- account の `value`: ID・メールアドレス・パスワード・ハッシュ・社員番号・氏名・PHS 番号・組織の ID・6 桁の検証コード・トークンの値と用途・サインインの失敗の理由・ユーザー情報（`Profile`）・送り元・サインインの試行の記録
- account の `model`: アカウント、検証コード（ID はアカウントの ID）、パスワード設定用トークン（ID はトークンの値）
- session の `value`: アカウントの ID・セッションを区別する値・トークンの宛先・この 3 つの組（`RefreshSessionID`）・トークンの持ち主（`Subject`）
- session の `model`: リフレッシュセッション（ID は `RefreshSessionID`）、一時トークン（ID は値のハッシュ）
- systemuser の `model`: システムユーザー（集約のルート）と、その中のアクセスキー。決まり（削除したら変えられない、期限内のアクセスキーがあれば削除できない、期限切れのアクセスキーは無いものとして扱う、有効で期限内のキーだけでサインインできる）は `SystemUser` が持つ。名前の一意性はシステムユーザーをまたぐので、リポジトリと一意インデックスで守る
- サインインの試行に記録するメールアドレスだけは、入力されたままの文字列にする（存在しない値や形式が正しくない値も記録するため）
- `Account` は、資格情報（`credential`）・ロックの状態（`lockState`）・ユーザー情報（`Profile`）を名前付きのフィールドで持つ。埋め込みは使わない
- リポジトリは、`Snapshot()`（保存する値）と `RestoreAccount`（作り直し）で、エンティティの中身に触れずに読み書きする

## どこで何を確かめるか

| 確かめること | 場所 | 例 |
| --- | --- | --- |
| リクエストの形 | `platform/httpx`（`BindBody`）を各 `httpapi` が使う | 必須の項目があるか、文字列か（なければ FastAPI と同じ 422） |
| サインインしているか | `session/httpapi` のミドルウェア | Cookie のトークン、期限切れなら自動でリフレッシュ |
| 値の決まり | `domain/internal/value` の値オブジェクト | メールアドレスの形式、パスワードは 8〜50 文字、社員番号は 1〜11 文字、PHS 番号は 4 文字 |
| 状態の決まり | `domain/internal/model` のエンティティ、`policy` | パスワードを変えるとロックが解除される、5 回続けて失敗するとロック、検証コードは 3 回間違えると作り直し |
| 権限・存在・順番 | `app` | 管理者でなければユーザーを作れない、リンクのコードは一度しか使えない |
| 一意性 | データベースの制約 → `infra` が `domain` のエラーに変換 | メールアドレス・社員番号の重複 |

## エラー

決まりは [ADR-008](../adr/008-error-handling.md)。応答の形（今の API と `/api/v3`）は [docs/api](./api/) の「エラーの形」。エラーコードは各コンテキストの `httpapi/internal/errmap` にだけある。

## テスト

| 層 | テスト |
| --- | --- |
| `domain` | 単体テスト（データベースなし） |
| `app` | `infra` と組み合わせた結合テスト（`-tags integration`、外部のテストパッケージ `app_test`）。偽物（fake）を使う単体テストはまだ少ない（`docs/follow-ups.md`） |
| `infra` | 結合テスト（Testcontainers の PostgreSQL） |
| `httpapi`・`platform/httpx` | 単体テスト |
| 依存 | `archtest` |
| 全体 | `apitest`（ほかのアプリとの約束を守っているかを、HTTP で外から確かめる） |
