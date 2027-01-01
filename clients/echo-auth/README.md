# echo-auth

[`auth-go`](https://github.com/IT-TEPPEN/auth/tree/main/clients/auth-go) を Echo（v5）のアプリで使うためのつなぎ。設定、サインイン状態の置き場、動きは `auth-go` の README のとおり。パッケージ名は `echoauth`。

Go 1.26 以上。認証アプリは 1.5.0 以上の 1.x。

```bash
go get github.com/IT-TEPPEN/auth/clients/echo-auth
```

```go
e := echo.New()
echoauth.AddRoutes(e, auth) // /auth/sign-in など

// 人。画面からも、ほかのアプリ経由でも
e.GET("/orders", echoauth.AuthorizePerson(auth, "orders:read")(func(who teppenauth.Person, c *echo.Context) error {
	// その人として、ほかのアプリの API を呼ぶ
	token, err := who.TokenFor(c.Request().Context(), stock)
	if err != nil {
		auth.Refuse(c.Response(), c.Request(), err)
		return nil
	}
	...
}))
```

`AuthorizeSystemUser` と `AuthorizePersonOrSystemUser` も、`auth-go` と同じ。

`Authorize…` を書き忘れた画面も守るには、`e.Group("", echoauth.RequireSignIn(auth))` に画面を登録する。**ほかのアプリに開く API は、このグループに入れない。** 入れると、ほかのアプリは 401 になる。`e.Use` は、書く順番に関係なくすべてのルートに効くので使わない。
