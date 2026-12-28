# ADR-008: エラーの扱い

## Status
Accepted

ADR-006 の「5. エラーハンドリング」（`DomainError` の例）を置き換える。新しい API（`/api/v3`）の応答の形は ADR-018。

## Context
- リクエストの処理で DB などが失敗すると、エラーはそのまま（`return err`）返り、ログには元のエラーの文字列だけが残っていた。どのユースケースの、どの操作で失敗したかが分からなかった。
- app が判別してよいエラーは domain（と app 自身）のものだけにしたい。app が DB のエラーで分岐すると、app が infra（DB のライブラリ）に依存する。
- 応答の形式（フロントがエラーをフォームの項目に対応づける形）は、今は Python 版と同じでなければならない。将来は形式を変えるかもしれない。

Go では、エラーを「どの層で起きたか」で型に分けることは少ない。呼ぶ側が分岐に使うのは、エラーの意味（見つからない、重複、入力の誤りなど）だからである。

## Decision

### 1. エラーは「意味」で分け、層では分けない

| 使い分け | 書き方 | 判別 |
| --- | --- | --- |
| 呼ぶ側が分岐したい、決まった失敗 | 意味ごとの値 `var ErrSignInFailed = errors.New(...)` | `errors.Is` |
| 分岐に加えて中身（項目名・上限など）も要る失敗 | 意味ごとの型（例: `validation.Error`） | `errors.As` |
| 想定外の失敗（DB・SMTP など） | 操作名を付けて包む（2） | 判別しない。ログで読む |

- 意味ごとの値と型は、その決まりを持つ層（domain、または app）で定義する。
- 層ごとの型（`InfraError` など）は作らない。

### 2. 想定外の失敗には、操作名を付けて包む

infra のアダプター（`infra/internal/*`）とユースケース（`app/internal/usecase`）の公開メソッドは、最初の文で操作名を付ける。

```go
func (r *PostgresSiteRepository) Create(ctx context.Context, site *domain.Site) (err error) {
	defer derrors.Wrap(&err, "site.PostgresSiteRepository.Create")
```

- 操作名は `<コンテキスト>.<型>.<メソッド>`。引数は入れない（メールアドレスやトークンがログに出ないように）。
- 原因は `%w` で鎖に残るので、`errors.Is` / `errors.As` はそのまま使える。
- ログの 1 行で、ユースケースから元のエラーまで分かる。
  - 例: `site.AddSiteUsecase.Run: site.PostgresSiteRepository.Create: ERROR: ...`
- `derrors`（`platform/derrors`）は golang.org/x/pkgsite の `internal/derrors` と同じ形。
- archtest が、対象のメソッドが `defer derrors.Wrap(&err, ...)` で始まっていることを確かめる。

### 3. 各層が判別してよいエラー

| 層 | 判別してよいエラー | 返すエラー |
| --- | --- | --- |
| domain | なし | 意味ごとの値と型 |
| infra | 外部のライブラリのエラー | 想定した失敗は domain のエラーに翻訳する（例: 一意制約の違反 → `ErrDuplicateEmail`、行がない → `nil`、トークンの検証エラー → `ErrToken*`）。想定外の失敗は包んで返す |
| app | domain と app 自身のエラーだけ | 意味ごとの値と型。想定外の失敗は、中を見ずに包んで返す |
| httpapi | app と domain のエラーだけ | 応答に変換する。それ以外は 500 にし、包まれたエラーをログに出す |

- app が分岐したい失敗は、すべて domain（または app）のエラーとして定義し、infra がそれに翻訳する。
- domain と app は外部のライブラリを import しない（archtest で確かめる）。そのため、DB のライブラリのエラーで分岐するコードは書けない。

### 4. 応答の形式は httpapi だけが決める

- domain と app のエラーは、表示用の文章や HTTP のステータスを持たない。入力の誤りは、項目名と種類（未入力・短い・長い・形式）と上限・下限を持つ。
- 文章と応答の形式は、各コンテキストの `httpapi/internal/errmap` が作る。
- 今の形式は Python 版と同じにする（フロントが Python 版の形式で作られているため）。
  - 形の誤り（422）: `{"detail":[{"type","loc":["body","<項目>"],"msg","input"}]}`
  - 値の誤り（400）: `{"detail":[{"name":"<項目>","type","msg"}]}`
  - それ以外: `{"detail":"[<コード>] <メッセージ>"}`
- 新しい API（`/api/v3`）の形式は ADR-018 で決めた（RFC 9457 の Problem Details に、項目ごとの `field` と `code` を足す）。変えるのは `errmap` と `platform/httpx` だけで、domain と app は変えない。

### 5. 中断（context）を下まで届ける

- ハンドラーはユースケースに `*gin.Context` を `context.Context` として渡す。gin の `ContextWithFallback` をオンにして、リクエストの中断と期限が、ユースケース・リポジトリ・SMTP まで届くようにする（`platform/httpx` の `New`）。
- サーバーは停止の合図（SIGTERM・Ctrl-C）で新しい接続を受け付けなくなり、処理中のリクエストが終わるのを待ってから止まる（`httpx.Serve`）。読み込み・書き込みのタイムアウトも設定する。
- 中断されたときのエラー（`context.Canceled` など）は、ほかの想定外の失敗と同じく、包んで返す。

### 6. 入力の誤りは、まとめて返す

- 形の誤り（必須か、文字列か）は、すべての項目をまとめて 422 で返す（FastAPI と同じ）。
- 値の誤りは、1 回の確認で、すべての項目をまとめて 400 で返す。
- 例外は、管理者によるユーザー作成。メールアドレスが正しくなければ、そのエラーだけを返す（Python 版と同じ）。

## Consequences

### Positive
- 500 のログから、どのユースケースの、どの操作で失敗したかが分かる。
- app が DB などのエラーに依存しないことを、import のルールで保証できる。
- 応答の形式を変えても、domain と app は変わらない。

### Negative
- infra とユースケースの公開メソッドは、戻り値に名前を付け、`defer` を 1 行書く必要がある（archtest が書き忘れを見つける）。
