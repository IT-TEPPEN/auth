module github.com/IT-TEPPEN/auth/clients/echo-auth

go 1.26.0

require (
	github.com/IT-TEPPEN/auth/clients/auth-go v0.1.0
	github.com/labstack/echo/v5 v5.5.0
)

require github.com/go-jose/go-jose/v4 v4.1.9 // indirect

replace github.com/IT-TEPPEN/auth/clients/auth-go => ../auth-go
