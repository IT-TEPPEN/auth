# リリースと版の付け方

サーバー（Docker イメージ）とライブラリ（`clients/`）を公開する手順と、版の番号の決まり。

- 古い使い方をなくすとき・確かめ方を厳しくするときの決まりは [ADR-017](../adr/017-compatibility-policy.md)
- 本番の版を上げる・1 つ前の版に戻す手順は [docs/upgrade.md](./upgrade.md)
- いつ公開するか（公開を提案するきっかけ）は [docs/roadmap.md](./roadmap.md) の 1「公開のタイミング」

## サーバー

Actions の「Release」を `main` で実行し（「Run workflow」でバージョンを指定）、公開する（[`.github/workflows/release.yml`](../.github/workflows/release.yml)）。

1. イメージを 1 回だけビルドする
2. そのイメージで、[apitest](../apitest/)（ほかのアプリとの約束を HTTP で確かめるテスト）、OpenID の適合性テスト（[`frontend/e2e/conformance`](../frontend/e2e/conformance/)）、1 つ前の版への切り戻しの確認（[ADR-014](../adr/014-rollback-to-previous-version.md)）を流す
3. 通ったら、同じイメージを Docker Hub の `iteppen/auth` に公開する
4. 公開できたら、そのコミットに git タグ `vX.Y.Z` を付け、GitHub のリリースを作る

マイナー以上を出す前に、RDS の CA の一覧（`backend/internal/vault/infra/internal/downstream/rds-global-bundle.pem`）を、AWS が配る今のもの（URL は同じ場所の `postgres.go`）にする。古いと、新しい CA を使う RDS の秘密を入れ替えられない。

タグは公開に成功したあとで付けるので、タグがあれば、その版は必ず公開されている（タグを push しても公開は始まらない）。

- 公開するイメージのタグは `1.2.3`・`1.2`・`1`。`1` や `1.2` を指定すれば、互換を保ったまま修正や機能を受け取れる。`latest` は作らない
- 公開済みのバージョンは上書きしない。`main` に入っていないコミットは公開しない
- 「公開してタグを付ける」を外すと、ビルドと確認だけを行う（試し実行）
- 公開したがタグがない版（タグ付けだけ失敗した場合など）は、同じバージョンでもう一度実行すれば、ビルドと公開を飛ばして、イメージが作られたコミットにタグだけを付ける
- 1 つ前の版に戻せない版は、「1 つ前の版に戻せない版として出す」（`no_rollback`）にして出す（ADR-014 の 5）

## ライブラリ（`clients/`）

- 公開は、ライブラリのワークフロー（react-auth は「Publish react-auth」、fastauth は「Publish fastauth」、ほかの Python のライブラリは「Publish a Python library」、ワークスペースの TypeScript のライブラリは「Publish a TypeScript library」、Go のライブラリは「Publish a Go library」でライブラリを選ぶ。ASP.NET Core は「Publish aspnetcore-auth」）を `main` で実行して行う。公開に成功したら、ワークフローがタグ `<ライブラリ名>-v<版>`（例：`react-auth-v0.3.1`。Go だけは `clients/auth-go/v0.1.0` の形）を付ける。サーバーのタグ `vX.Y.Z` とは別に出す
- npm・PyPI・NuGet には Trusted Publishing（GitHub Actions の OIDC）で公開し、トークンを置かない
- npm の Trusted Publishing は、npm にあるパッケージにしか設定できない。新しいパッケージは、最初に中身のない `0.0.1` を手で公開して設定し（`0.0.1` は使わないよう deprecate する）、本物は `0.1.0` からワークフローで公開する
- 番号は semver。対応する認証アプリの版は、各ライブラリの README に書く
- PR のたびに Actions の「Clients」で確かめる

## 版の付け方（サーバー）

外から使う側（ブラウザの画面・他アプリ・`fastauth` や react-auth などのライブラリ・運用者）から見た互換で決める。

| 上げる番号 | いつ | 例 |
| --- | --- | --- |
| メジャー（`2.0.0`） | 使う側が何かを変えないと動かなくなる | API やトークンの中身の削除・意味の変更、環境変数の削除・改名、切り替えに手作業が要る変更 |
| マイナー（`1.1.0`） | 使う側はそのままで動き、できることが増える | API・画面・トークンの項目・環境変数の追加（スイッチで止めた機能も含む）、データベースのマイグレーション（追加だけ） |
| パッチ（`1.0.1`） | 使う側はそのままで動き、できることも変わらない | 不具合の修正、依存ライブラリの更新。マイグレーションは含めない |

- マイグレーションを含む版はマイナー以上にする。1.2.0 からは、1 つ前の版にイメージを戻すだけで戻せるようにする（ADR-014）。戻せない版は、リリースノートにそう書き、戻すときはデータベースのスナップショットから戻す
- 今の認証の流れを OIDC などに置き換えて、古い API をなくすときに `2.0.0` にする
- 古い使い方をなくす前に、「やめる予定」にしてから最低 3 か月置く（ADR-017 の 2。安全を優先するときは短くすることがある）
- **例外**：使っている環境がもうない機能（切り替えのためだけの機能など）は、ログで使われていないことを確かめたうえで、マイナーで外してよい。例：1.2.0 の `import-legacy`・`LEGACY_DATABASE_URL`、列 A のあとの `/api/v2/tokens`（ADR-020 の 5）
- apitest は、項目や API が足されることは許す（足された項目を外して比べる）。消したり意味を変えたりしたら落ちるので、そのときはメジャーにする
