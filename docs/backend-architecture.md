# バックエンドの層の構成

> 構成は [ADR-007](../adr/007-backend-package-structure.md)（提案中）で見直している。ADR-007 が決まったら、コードとこの文書を作り替える。

[ADR-006](../adr/006-backend-development-standards.md) の DDD の層に沿って作る。
ADR の「Go 言語の思想を優先」に従い、パッケージは `entities/`・`repositories/` のような種類ではなく、概念（集約）ごとに分ける。

```
backend/internal/
├── domain/              ドメイン層（外部に依存しない）
│   ├── account/         アカウント: 値オブジェクト、エンティティ、サインイン失敗の判定、検証コード、
│   │                    パスワード設定用トークン、知らせ（メールの文面）、リポジトリのインターフェース
│   └── session/         サインイン状態: リフレッシュセッション、アクセストークンの中身、トークンのインターフェース
├── application/
│   └── auth/            ユースケース: ドメインを組み合わせ、保存・通知・トランザクションを扱う
├── infrastructure/      インフラ層: ドメインのインターフェースの実装
│   ├── store/           リポジトリ（PostgreSQL）、トランザクション
│   ├── token/           トークンの署名と検証（JWT、RS256）、署名鍵
│   ├── password/        パスワードのハッシュ（argon2id、移行したパスワードの照合）
│   ├── mail/            知らせの送信（SMTP）
│   ├── database/        接続とマイグレーション
│   └── legacyimport/    Python 版からのデータ移行
└── interfaces/
    └── httpapi/         HTTP: ルーティング、リクエストの形の確認、エラーを API の形（Python 版と同じ）に変換
```

依存の向きは `interfaces → application → domain ← infrastructure`。
組み立ては `cmd/server/main.go` で行う。

## どこで何を確かめるか

| 確かめること | 場所 | 例 |
| --- | --- | --- |
| リクエストの形 | `interfaces/httpapi`（`bindBody`） | 必須の項目があるか、文字列か（なければ FastAPI と同じ 422） |
| 値の決まり | `domain/account` の値オブジェクト | メールアドレスの形式、パスワードは 8〜50 文字、社員番号は 1〜11 文字、PHS 番号は 4 文字 |
| 状態の決まり | `domain` のエンティティ・関数 | パスワードを変えるとロックが解除される、5 回続けて失敗するとロック、検証コードは 3 回間違えると作り直し |
| 権限・存在・順番 | `application/auth` | 管理者でなければユーザーを作れない、リンクのコードは一度しか使えない |
| 一意性 | データベースの制約 → `domain/account` のエラー | メールアドレス・社員番号の重複（`account.ErrDuplicateEmail` など） |

値オブジェクトは、正しい値でなければ作れない（`account.NewEmail` などがエラーを返す）。
HTTP 以外の経路（起動時の管理者作成など）も、同じ値オブジェクトを通るので、同じ決まりがかかる。

## エラー

- ドメインは、HTTP と関係のないエラーを返す（`*account.ValidationError` は、項目名と理由（短すぎる、長すぎる、形式が違う、ない）を持つ）
- ユースケースのエラーは `application/auth/errors.go`
- `interfaces/httpapi/errors.go` が、これらを Python 版と同じステータス・コード（`UAU007` など）・メッセージに変換する。
  エラーコードは API の契約なので、ここにだけ書く
