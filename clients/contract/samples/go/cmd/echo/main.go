package main

import (
	"log"
	"net/http"

	samples "github.com/IT-TEPPEN/auth/clients/contract/samples/go"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
	"github.com/labstack/echo/v5"
)

func main() {
	signIn, err := samples.NewSignIn()
	if err != nil {
		log.Fatal(err)
	}
	api, err := samples.NewAPI()
	if err != nil {
		log.Fatal(err)
	}

	e := echo.New()
	for _, route := range signIn.Routes() {
		e.Add(route.Method, route.Path, echo.WrapHandler(route.Handler))
	}

	people := e.Group("", echo.WrapMiddleware(signIn.Require))
	people.GET("/orders", showUser)
	people.POST("/orders", showUser)
	people.GET("/stock-token", func(c *echo.Context) error {
		token, err := signIn.APIToken(c.Request(), samples.Stock())
		if err != nil {
			signIn.Refuse(c.Response(), c.Request(), err)
			return nil
		}
		return c.JSON(http.StatusOK, map[string]string{"token": token})
	})

	e.GET("/api/orders", showCaller, echo.WrapMiddleware(api.RequireScopes("orders:read")))
	e.POST("/api/orders", showCaller, echo.WrapMiddleware(api.RequireScopes("orders:read", "orders:write")))

	log.Fatal(e.Start(samples.Address()))
}

func showUser(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]int64{"user_id": teppenauth.UserFrom(c.Request().Context()).ID})
}

func showCaller(c *echo.Context) error {
	return c.JSON(http.StatusOK, teppenauth.CallerFrom(c.Request().Context()))
}
