# gin-auth

[`auth-go`](https://github.com/IT-TEPPEN/auth/tree/main/clients/auth-go) を Gin のアプリで使うためのつなぎ。設定、サインイン状態の置き場、動きは `auth-go` の README のとおり。パッケージ名は `ginauth`。

Go 1.26 以上。まだ公開していない（タグがない）。

```bash
go get github.com/IT-TEPPEN/auth/clients/gin-auth
```

```go
r := gin.Default()
ginauth.AddRoutes(r, signIn) // /auth/sign-in など

// サインインした人だけ
people := r.Group("/", ginauth.Middleware(signIn.Require))
people.GET("/orders", func(c *gin.Context) {
	user := teppenauth.UserFrom(c.Request.Context())
	...
})

// 人の代わりに、ほかのアプリの API を呼ぶ
people.GET("/stock", func(c *gin.Context) {
	token, err := signIn.APIToken(c.Request, stock)
	if err != nil {
		signIn.Refuse(c.Writer, c.Request, err)
		return
	}
	...
})

// ほかのアプリに提供する API
r.GET("/api/orders", ginauth.Middleware(api.RequireScopes("orders:read")), func(c *gin.Context) {
	caller := teppenauth.CallerFrom(c.Request.Context())
	...
})
```

アプリ全体でサインインを求めるときは `r.Use(ginauth.Middleware(signIn.Require))` とし、ほかのアプリに提供する API は、それより前に登録する。
