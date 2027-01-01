# auth-go

Go のアプリに、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでサインインする。認証アプリの `OIDC_ENABLED=true` のときに使える。パッケージ名は `teppenauth`。

標準の `net/http` で動く。フレームワークを使わないアプリは、これだけでよい。

| フレームワーク | 使うもの |
| --- | --- |
| `net/http`、`http.Handler` を使うもの（chi など） | このライブラリ |
| Echo（v5） | このライブラリと [`echo-auth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/echo-auth) |
| Gin | このライブラリと [`gin-auth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/gin-auth) |

Go 1.25 以上。認証アプリは 1.5.0 以上の 1.x。

## 使い方

1. 入れる。

   ```bash
   go get github.com/IT-TEPPEN/auth/clients/auth-go
   ```

2. 持ち主が、認証アプリで SSO の設定を作り（`client_type` は `confidential`、サインインの戻り先は `<アプリの URL>/auth/callback`、サインアウトの戻り先は `<アプリの URL>/`。末尾の `/` も要る）、`client_secret` を発行する。
3. 環境変数を設定する。

   | 環境変数名 | 説明 | 例 |
   | --- | --- | --- |
   | AUTH_ISSUER_URL | 認証アプリの公開 URL | https://auth.example.com |
   | AUTH_APP_ID | 認証アプリでの、アプリの ID | app-3Fq9LmT2 |
   | AUTH_CLIENT_SECRET | 2 で発行した値。秘密なので、リポジトリに入れない | auth_cs_… |
   | AUTH_APP_URL | ブラウザから見た、このアプリの URL（末尾の `/` なし） | https://orders.example.com |

4. サインイン状態の置き場（`SessionStore`）を用意する（下の「サインイン状態の置き場」）。
5. アプリに組み込む。

   ```go
   auth, err := teppenauth.New(teppenauth.Options{SessionStore: sessions})
   if err != nil {
   	return err
   }

   mux := http.NewServeMux()
   auth.AddRoutes(mux) // /auth/sign-in など
   mux.Handle("GET /orders", auth.AuthorizePerson()(orders))
   ```

   ```go
   func orders(who teppenauth.Person, w http.ResponseWriter, r *http.Request) {
   	... // who.ID、who.Profile.Name など
   }
   ```

サインアウトは、`/auth/sign-out` に POST するフォームを置く。認証アプリからもサインアウトして、アプリのトップに戻る。スクリプトから呼ぶと `{"next_url": …}` を返すので、画面をその URL に移す。

```html
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>
```

## 通す相手を決める（`Authorize…`）

API ごとに、通す相手を書く。書いた相手だけが通る。

```go
// 人。画面からだけ
mux.Handle("GET /settings", auth.AuthorizePerson()(settings))

// 人。画面からも、ほかのアプリ経由でも
mux.Handle("GET /orders", auth.AuthorizePerson("orders:read")(orders))

// システムユーザーだけ
mux.Handle("POST /import", auth.AuthorizeSystemUser("orders:write")(runImport))

// どちらも
mux.Handle("GET /summary", auth.AuthorizePersonOrSystemUser("orders:read")(summary))
```

だれが来たかは、最初の引数で受け取る。

```go
func orders(who teppenauth.Person, w http.ResponseWriter, r *http.Request)
func runImport(who teppenauth.SystemUser, w http.ResponseWriter, r *http.Request)

func summary(who teppenauth.Who, w http.ResponseWriter, r *http.Request) {
	switch who := who.(type) {
	case teppenauth.Person:
	case teppenauth.SystemUser:
	}
}
```

| 項目 | `Person`（人） | `SystemUser`（システムユーザー。人はいない） |
| --- | --- | --- |
| `ID` | その人の ID | システムユーザーの ID（`sysuser-…`） |
| `ClientID` | 呼んできたアプリの ID。画面から直接なら `""` | 呼んできたアプリの ID |
| `Scopes`・`JTI` | そのアプリのトークンのスコープと ID。直接なら空 | 同じ |
| `Profile` | 画面から直接のときだけ：`Email`・`Name`・`LastName`・`FirstName`・`EmployeeNum`・`PHSNumber`・`Organizations`。ほかのアプリ経由なら `nil` | ない |
| `TokenFor(ctx, API)` | その人として、ほかのアプリの API を呼ぶトークン | ない |

- スコープを書くと、ほかのアプリに開く。書かなければ、ほかのアプリは通らない。
- `AuthorizeSystemUser` のスコープの書き忘れと、相手に合わない処理は、コンパイルのエラーになる。設定が足りなければ、`Authorize…` が起動のときに panic する。
- どのデータを見せてよいかは、このライブラリは確かめない。`who` を見て、アプリが決める。
- 認証アプリでプロフィールを登録していない人は、氏名と番号が `nil`。`Organizations` は、持ち主が認証アプリの画面で `own-organization:read` を「人の代わり」として申し込むまで `nil`。
- 監査ログに `ClientID`・`ID`・`JTI` を残すと、`JTI` から、認証アプリがトークンを出したときの記録をたどれる。
- 画面を開く GET で、サインインしていなければ、サインインに移る。それ以外は 401。ほかのアプリは、トークンが正しくなければ 401、スコープが足りないか、書いていない相手なら 403。認証アプリに確かめられなければ 503。

### 全体でサインインを求める

`Authorize…` を書き忘れた画面も守るには、`auth.RequireSignIn` で全体を包む。`/auth/sign-in` や `/auth-setup` は、このときも通る。

`RequireSignIn` は、サインインした人だけを通す。**ほかのアプリに開く API は、外に置く。** 中に置くと、ほかのアプリは 401 になる。

```go
root := http.NewServeMux()
root.Handle("/api/", apis)                   // ほかのアプリに開く API
root.Handle("/", auth.RequireSignIn(pages))  // 残り
```

## サインイン状態の置き場

アプリのすべてのプロセスから同じ場所を使う。中身は秘密。

```sql
CREATE TABLE app_sessions (key text PRIMARY KEY, value text NOT NULL, expires_at timestamptz NOT NULL);
```

```go
// PostgreSQL（pgx）の例
type Sessions struct{ pool *pgxpool.Pool }

func (s Sessions) Read(ctx context.Context, key string) (value string, found bool, err error) {
	err = s.pool.QueryRow(ctx, "SELECT value FROM app_sessions WHERE key = $1", key).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return value, err == nil, err
}

func (s Sessions) Add(ctx context.Context, key, value string, expiresAt time.Time) error {
	if _, err := s.pool.Exec(ctx, "DELETE FROM app_sessions WHERE expires_at < CURRENT_TIMESTAMP"); err != nil {
		return err
	}
	insert := "INSERT INTO app_sessions (key, value, expires_at) VALUES ($1, $2, $3)"
	_, err := s.pool.Exec(ctx, insert, key, value, expiresAt)
	return err
}

func (s Sessions) Replace(ctx context.Context, key, oldValue, newValue string) (replaced bool, err error) {
	update := "UPDATE app_sessions SET value = $3 WHERE key = $1 AND value = $2"
	res, err := s.pool.Exec(ctx, update, key, oldValue, newValue)
	return res.RowsAffected() == 1, err
}

func (s Sessions) Delete(ctx context.Context, key string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM app_sessions WHERE key = $1", key)
	return err
}
```

`Replace` は、値が `oldValue` のままのときだけ書き換え、書き換えたかを返す。**読んでから書く 2 つの文に分けない。** 同じリフレッシュトークンを 2 回使うと、認証アプリは盗まれたとみなし、その人のサインインをすべてのアプリで止めるため。

## 来た人として、ほかのアプリの API を呼ぶ

1. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「人の代わり」で申し込む。許すかは、その API の持ち主が決める。
2. 呼ぶ API の識別子と、そこで使うスコープを `OtherAPIs` で渡す。

   ```go
   var stock = teppenauth.OtherAPI{
   	Identifier: "https://auth.example.com/apis/api-3Fq9LmT2",
   	Scopes:     []string{"items:read"},
   }

   auth, err := teppenauth.New(teppenauth.Options{
   	SessionStore: sessions,
   	OtherAPIs:    []teppenauth.OtherAPI{stock},
   })
   ```

3. `TokenFor` でトークンを受け取って呼ぶ。来た人が画面から直接でも、ほかのアプリ経由でも、同じ書き方。

   ```go
   token, err := who.TokenFor(r.Context(), stock)
   if err != nil {
   	auth.Refuse(w, r, err) // サインインに移る、または 401・403・503
   	return
   }
   // Authorization: Bearer <token> を付けて呼ぶ
   ```

- 画面から直接来た人は、サインインのときに、書いた API すべての同意をまとめて求める。API かスコープを書き足すと、サインイン済みの人も、次の操作でサインインに移る（認証アプリにサインイン済みなら、必要なときに同意画面だけが出る）。
- ほかのアプリ経由で来た人として、さらに次の API を呼ぶ（例：勤怠 → 経費 → 会計の、経費）には、「アプリの承認」も要る。本人の同意画面は出ない。
- トークンは 5 分まで使い回し、ライブラリが取り直す。アプリで保管しない。ブラウザにも渡さない。
- 許されたスコープだけが渡る。足りないと、呼んだ API が 403 を返す。1 つも許されていない API なら 403。
- サインインや許可が続いていなければ 401、認証アプリからトークンを取れない（承認が済んでいないときも）なら 503。503 のわけはログに出る。
- サインインしたあとに API の持ち主が許したときは、その人がサインインし直すと使えるようになる。
- トークンは、送った相手がそのまま使える。識別子と違うアプリの URL に送らない。

## システムユーザーとして、ほかのアプリの API を呼ぶ

夜間の集計など、人がいない処理から呼ぶときに使う。**人から来た操作では、必ず `who.TokenFor` を使う。** アプリのシステムユーザーで呼ぶと、その人には見えないはずのデータまで取れてしまう。`SystemUser` から呼ばれたときは `TokenFor` がない。次の API も、アプリ自身のシステムユーザーで呼ぶ。

1. アプリの承認を済ませる（下）。
2. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「システムユーザー」として申し込む。許すかは、その API の持ち主が決める。
3. 持ち主が、システムユーザーを作り、2 のスコープを割り当てる。
4. システムユーザーの ID を、環境変数 `AUTH_SYSTEM_USER_ID` に設定する（例：`sysuser-…`）。
5. `ClientAsSystemUser` が返す `*http.Client` で呼ぶ。

   ```go
   stock := auth.ClientAsSystemUser("https://auth.example.com/apis/api-3Fq9LmT2") // 呼ぶ API の識別子

   res, err := stock.Get("https://stock.example.com/items")
   ```

- トークンは期限の前まで使い回す。401 で断られたら、取り直して 1 回だけ送り直す。それでも断られたときと、403 などは、答えをそのまま返す。
- 1 回しか読めない本文（`http.Request` の `GetBody` がないもの）は送り直せないので、401 をそのまま返す。次の呼び出しは、新しいトークンで送る。
- トークンが取れないときは、送らずにエラーを返す。`errors.As` で見分ける：承認されていなければ `*AppNotApprovedError`、ほかは `*AuthAppError`（断られたときは `RefusedWith` にわけが入る。スコープが割り当てられていないなど）。
- API ごとにシステムユーザーを分けるときは、`auth.ClientAs("sysuser-…", 識別子)` と書く。
- トークンは、書いた URL の相手に渡る。識別子と違うアプリの URL を呼ばない。
- 待つ時間の上限は、Go の標準と同じで、ない。要るときは `stock.Timeout` に入れる。

## ほかのアプリに API を提供する

認証アプリに登録したほかのアプリが、認証アプリのトークンで呼ぶ API を作る。サインインを使わないアプリでは、`SessionStore` を渡さなくてよい。

1. 持ち主が、認証アプリの画面で API とスコープを登録する。
2. 環境変数 `AUTH_ISSUER_URL`（認証アプリの公開 URL）と `AUTH_API_IDENTIFIER`（登録した API の識別子）を設定する。
3. 必要なスコープを `Authorize…` に書く（「通す相手を決める」）。

## アプリの承認

ほかのアプリ経由で来た人として、さらに次のアプリの API を呼ぶときと、システムユーザーとしてほかのアプリの API を呼ぶときは、認証アプリの管理者にアプリを承認してもらう。鍵を作ることと、公開鍵を認証アプリに見せることは、このライブラリがする。

1. 環境変数 `AUTH_ISSUER_URL` と `AUTH_APP_ID`（認証アプリが払い出したアプリの ID）を設定する。
2. 鍵の置き場を `KeyStore` で渡す。

   ```go
   auth, err := teppenauth.New(teppenauth.Options{
   	SessionStore: sessions,
   	KeyStore:     teppenauth.FileKeyStore("/data/auth/app-key.json"),
   })
   ```

3. 持ち主が、認証アプリのアプリの画面で「アプリの URL」を入れ、「承認」で申し込む。認証アプリのサーバーが、`<アプリの URL>/auth-setup/jwks.json` から公開鍵を取る。
4. 管理者が承認すると使えるようになる。`<アプリの URL>/auth-setup` に「承認済み」と出る。

- **鍵の置き場は、コンテナを作り直しても消えず、アプリのすべてのサーバーが同じものを読み書きする場所にする。** 秘密の鍵が入る。DB などに置くなら、`Read` と `Write` を持つ `KeyStore` を渡す（`Read` は、まだなければ `""` を返す。`Write` は、渡された文字列で丸ごと置き換える）。
- どちらの URL も、サインインなしで開ける。出すのは公開してよい情報だけ。
- 鍵を入れ替えるときは、認証アプリの画面で「鍵を入れ替える」を押す。承認されるまでは、いまの鍵を使う。鍵がもれたときは、先に管理者に承認を外してもらう。

## 動き

- サインインしていない人が画面を開くと、サインインに移り、終わると同じ画面に戻る。スクリプトからの呼び出しには 401 を返す。
- 入口、答えのステータス、5 分ごとの確認は、[すべてのライブラリに共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) のとおり。
- ログは `log/slog` の標準のロガーに出す。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。

## 開発（メンテナー向け）

```bash
cd clients/auth-go
go test ./...
```

HTTP を通したテストは、`clients/contract` にある。
