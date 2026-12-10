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
    ├── platform/        技術的な共通部品（業務の知識は持たない）
    │   ├── config/      設定（環境変数）
    │   ├── database/    接続、マイグレーション（migrations/）、トランザクション
    │   ├── httpx/       ルーターの土台、リクエストの形の確認（FastAPI と同じ 422）、Cookie、エラーの書き出し。
    │   │                Python 版のフレームワーク（FastAPI・Starlette）と同じ答え方（CORS、404・405、末尾の / の転送、本文の読み込み、500、/docs・/openapi.json）
    │   ├── mail/        SMTP でのメール送信
    │   ├── kms/         エンベロープ暗号（データ鍵を KMS の鍵で暗号化する。ADR-021 の 5）。コンテキストの infra は Envelope だけを使う
    │   │   ├── local/   開発・テスト用のマスター鍵（KMS の実装。選ぶのは cmd/server だけ）
    │   │   └── awskms/  本番のマスター鍵（AWS KMS。選ぶのは cmd/server だけ）
    │   ├── secret/      乱数とハッシュ（I/O をしない）
    │   ├── derrors/     エラーに操作名を付ける
    │   └── pgtest/      結合テスト用の PostgreSQL（Testcontainers）
    └── archtest/        依存のルールのテスト
```

## 依存のルール

ADR-007 の表のとおり。`internal/archtest` が `go test ./...` で確かめる。

- `domain` は標準ライブラリだけを使う。`app` も外部のライブラリは使わない（DB などのエラーで分岐できないようにするため）
- コンテキストどうしは import しない。必要なときは、使う側にポートを置き、`cmd/server` でつなぐ
  - 例: session はトークンに氏名や組織を入れるため、`session/app` の `SubjectReader` ポートを持ち、`cmd/server/subjects.go` が account と organization のユースケースでつなぐ
  - 例: account のハンドラーは、サインイン後にトークンを発行するため、`account/httpapi` の `SessionStarter` ポートを持ち、session のハンドラーがそれを満たす
- 保存済みの値から作り直す関数（`Restore...`、値を確かめない）は、同じコンテキストの `infra`（と domain の中）だけが呼ぶ
- domain の外では、domain の型を `domain.X{...}` で直接作らない（ファクトリーを使う）。すべてのフィールドが公開されている入れ物の型（入力・保存用・読み取り用の値）と、エラーと一緒に返すゼロ値（`return domain.X{}, err`）は除く
- domain の値は、基本型の名前付け（`type X string`）にしない（非公開のフィールドを持つ構造体にする）。結果や種類を表す列挙だけは、archtest に理由を書いて許す

## 層の中

ADR-007 の「1.1 層の中」のとおり。どの層も、入り口（`domain.go`・`app.go`・`infra.go`・`httpapi.go`）と `internal/` の下のパッケージに分ける。
`internal/` の下は Go の決まりでその層の外から import できないので、ほかの層は入り口で公開したものだけを使う。
中の依存の向き（domain は `value ← model ← それ以外`、app は `port ← usecase`、httpapi は `errmap ← handler`、infra は互いに import しない）は archtest で確かめる。

## ドメインモデル

- エンティティと値オブジェクトのフィールドは非公開。値は getter で読み、状態はメソッドでだけ変わる
- 作る関数は、値を確かめる「新規作成」と、リポジトリが使う「`Restore...`」だけ
- 値オブジェクトは `value`、エンティティ（`ID()` を持つ）は `model` に置く（ADR-007 の基準。archtest で確かめる）
  - account の `value`: ID・メールアドレス・パスワード・ハッシュ・社員番号・氏名・PHS 番号・組織の ID・6 桁の検証コード・トークンの値と用途・サインインの失敗の理由・ユーザー情報（`Profile`）・送り元・サインインの試行の記録
  - account の `model`: アカウント、検証コード（ID はアカウントの ID）、パスワード設定用トークン（ID はトークンの値）
  - session の `value`: アカウントの ID・セッションを区別する値・トークンの宛先・この 3 つの組（`RefreshSessionID`）・トークンの持ち主（`Subject`）
  - session の `model`: リフレッシュセッション（ID は `RefreshSessionID`）、一時トークン（ID は値のハッシュ）
  - systemuser の `model`: システムユーザー（集約のルート）と、その中のアクセスキー。決まり（削除したら変えられない、期限内のアクセスキーがあれば削除できない、期限切れのアクセスキーは無いものとして扱う、有効で期限内のキーだけでサインインできる）は `SystemUser` が持つ。名前の一意性はシステムユーザーをまたぐので、リポジトリと一意インデックスで守る
  - サインインの試行に記録するメールアドレスだけは、入力されたままの文字列にする（存在しない値や形式が正しくない値も記録するため）
- ID は値オブジェクト（`value.ID`）。「1 以上」という決まりはここだけにある。エンティティを作る前に払い出し（`Repository.NextID`、DB のシーケンス）、エンティティは `IsZero` で払い出し済みかを確かめる
- 複数の値にまたがる入力の確かめ方（サインアップ、管理者が作るユーザー、新しいパスワード）は `value` にあり、ユースケースはそれを呼ぶだけ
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

- `domain` と `app` は、HTTP と関係のないエラーを返す（入力の誤りは、項目名と理由を持つ `ValidationError`）
- 各コンテキストの `httpapi` が、自分のエラーを API の契約（Python 版と同じステータス・コード・メッセージ）に変換する。エラーコードは `httpapi` にだけ書く
- [ADR-008](../adr/008-error-handling.md) のとおり、エラーは意味（値と型）で分ける。app が判別するのは domain と app 自身のエラーだけ。infra は想定した失敗を domain のエラーに翻訳する
- infra のアダプターとユースケースの公開メソッドは、`defer derrors.Wrap(&err, "<コンテキスト>.<型>.<メソッド>")` で始める。500 のログに、ユースケースから元のエラーまでが 1 行で出る（archtest で確かめる）

## テスト

| 層 | テスト |
| --- | --- |
| `domain` | 単体テスト（データベースなし） |
| `app` | `infra` と組み合わせた結合テスト（`-tags integration`、外部のテストパッケージ `app_test`） |
| `infra` | 結合テスト（Testcontainers の PostgreSQL） |
| `httpapi`・`platform/httpx` | 単体テスト |
| 依存 | `archtest` |
| 全体 | `apitest`（ほかのアプリとの約束を守っているかを、HTTP で外から確かめる） |
