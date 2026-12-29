# auth-go

Go のアプリに、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでサインインする。認証アプリの `OIDC_ENABLED=true` のときに使える。パッケージ名は `teppenauth`。

標準の `net/http` のミドルウェアとして動く。フレームワークを使わないアプリは、これだけでよい。

| フレームワーク | 使うもの |
| --- | --- |
| `net/http`、同じ形のミドルウェアを使うもの（chi など） | このライブラリ |
| Echo（v5） | このライブラリ（つなぎ方は下の「Echo で使う」） |
| Gin | このライブラリと [`gin-auth`](https://github.com/IT-TEPPEN/auth/tree/main/clients/gin-auth) |

Go 1.25 以上。まだ公開していない（タグがない）。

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
   settings, err := teppenauth.SettingsFromEnvironment()
   if err != nil {
   	return err
   }
   signIn, err := teppenauth.NewSignIn(settings, sessions)
   if err != nil {
   	return err
   }

   mux := http.NewServeMux()
   signIn.AddRoutes(mux) // /auth/sign-in など
   mux.Handle("GET /orders", signIn.Require(http.HandlerFunc(orders)))
   ```

   ```go
   func orders(w http.ResponseWriter, r *http.Request) {
   	user := teppenauth.UserFrom(r.Context())
   	...
   }
   ```

   アプリ全体で求めるときは、`http.ListenAndServe(address, signIn.Require(mux))` とする。サインインの入口は、このときも通る。

サインアウトは、`/auth/sign-out` に POST するフォームを置く。認証アプリからもサインアウトして、アプリのトップに戻る。スクリプトから呼ぶと `{"next_url": …}` を返すので、画面をその URL に移す。

```html
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>
```

## Echo で使う

Echo の `WrapHandler` と `WrapMiddleware` で、そのままつながる。

```go
e := echo.New()
for _, route := range signIn.Routes() { // /auth/sign-in など
	e.Add(route.Method, route.Path, echo.WrapHandler(route.Handler))
}

// サインインした人だけ
people := e.Group("", echo.WrapMiddleware(signIn.Require))
people.GET("/orders", func(c *echo.Context) error {
	user := teppenauth.UserFrom(c.Request().Context())
	...
})

// ほかのアプリに提供する API
e.GET("/api/orders", ordersAPI, echo.WrapMiddleware(api.RequireScopes("orders:read")))
```

- `e.Use(echo.WrapMiddleware(signIn.Require))` は、書く順番に関係なくすべてのルートに効く。ほかのアプリに提供する API があるアプリでは、上のように `Group` で分ける。
- `signIn.Refuse(c.Response(), c.Request(), err)` で答えたあとは、`nil` を返す。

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

## サインインした人の代わりに、ほかのアプリの API を呼ぶ

呼ぶ API を `NewSignIn` に渡しておくと、サインインのときにまとめて許可を求める。

```go
stock := teppenauth.OtherAPI{
	Identifier: "https://auth.example.com/apis/api-a1b2c3d4", // 呼ぶ API の識別子
	Scopes:     []string{"items:read"},
}
signIn, err := teppenauth.NewSignIn(settings, sessions, stock)
```

```go
token, err := signIn.APIToken(r, stock)
if err != nil {
	signIn.Refuse(w, r, err) // サインインに移る、または 401・403・503
	return
}
// Authorization: Bearer <token> を付けて呼ぶ
```

- 持ち主が、認証アプリの画面で、そのスコープを「人の代わり」として申し込んでおく。
- トークンは使い回されるので、呼ぶたびに `APIToken` を使ってよい。ブラウザには渡さない。

## ほかのアプリに API を提供する

認証アプリに登録したほかのアプリが、認証アプリのトークンで呼ぶ API を作る。サインインの設定をしていないアプリでも使える。

1. 持ち主が、認証アプリの画面で API とスコープを登録する。
2. 環境変数 `AUTH_ISSUER_URL`（認証アプリの公開 URL）と `AUTH_API_IDENTIFIER`（登録した API の識別子）を設定する。
3. 必要なスコープを書く。

   ```go
   settings, err := teppenauth.APISettingsFromEnvironment()
   if err != nil {
   	return err
   }
   api := teppenauth.NewAPI(settings)

   mux.Handle("GET /api/orders", api.RequireScopes("orders:read")(http.HandlerFunc(ordersAPI)))
   ```

   ```go
   func ordersAPI(w http.ResponseWriter, r *http.Request) {
   	caller := teppenauth.CallerFrom(r.Context())
   	...
   }
   ```

- `Caller` の項目は `ClientID`（呼んできたアプリの ID）・`UserID`（人の代わりに呼んだとき）・`SystemUserID`（システムユーザーとして呼んだとき）・`Scopes`・`JTI`。
- どのデータを見せてよいかは、このライブラリは確かめない。`Caller` を見て、アプリが決める。
- `NewAPI` は、アプリで 1 つだけ作る（認証アプリの鍵を持つため）。
- この API は、`signIn.Require` の外に置く。中に置くと、ほかのアプリは 401 になる。

## 動き

- サインインしていない人が画面を開くと、サインインに移り、終わると同じ画面に戻る。スクリプトからの呼び出しには 401 を返す。
- 入口、答えのステータス、5 分ごとの確認は、[すべてのライブラリに共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) のとおり。
- `User` の `ID` のほかは `nil` がありうる。`Organizations` は、持ち主が認証アプリの画面で `own-organization:read` を「人の代わり」として申し込むまで `nil`。
- `UserFrom` と `CallerFrom` は、ミドルウェアを付け忘れた処理で呼ぶと panic する。
- ログは `log/slog` の標準のロガーに出す。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。

## 開発（メンテナー向け）

```bash
cd clients/auth-go
go test ./...
```

HTTP を通したテストは、`clients/contract` にある。
