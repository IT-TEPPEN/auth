# gin-auth

[`auth-go`](https://github.com/IT-TEPPEN/auth/tree/main/clients/auth-go) を Gin のアプリで使うためのつなぎ。設定、サインイン状態の置き場、動きは `auth-go` の README のとおり。パッケージ名は `ginauth`。

Go 1.26 以上。認証アプリは 1.5.0 以上の 1.x。

```bash
go get github.com/IT-TEPPEN/auth/clients/gin-auth
```

```go
r := gin.Default()
ginauth.AddRoutes(r, auth) // /auth/sign-in など

// 人。画面からも、ほかのアプリ経由でも
r.GET("/orders", ginauth.AuthorizePerson(auth, "orders:read")(func(who teppenauth.Person, c *gin.Context) {
	// その人として、ほかのアプリの API を呼ぶ
	token, err := who.TokenFor(c.Request.Context(), stock)
	if err != nil {
		auth.Refuse(c.Writer, c.Request, err)
		return
	}
	...
}))
```

`AuthorizeSystemUser` と `AuthorizePersonOrSystemUser` も、`auth-go` と同じ。

全体でサインインを求めるときは `r.Use(ginauth.RequireSignIn(auth))` とする。**ほかのアプリに開く API は、それより前に登録する。** 後ろに登録すると、ほかのアプリは 401 になる。
