package main

import (
	"log"
	"net/http"

	samples "github.com/IT-TEPPEN/auth/clients/contract/samples/go"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
	echoauth "github.com/IT-TEPPEN/auth/clients/echo-auth"
	"github.com/labstack/echo/v5"
)

func main() {
	auth := samples.NewAuth()
	e := echo.New()
	echoauth.AddRoutes(e, auth)

	e.GET("/orders", echoauth.AuthorizePerson(auth)(showPerson))
	e.POST("/orders", echoauth.AuthorizePerson(auth)(showPerson))

	stockToken := func(who teppenauth.Person, c *echo.Context) error {
		token, err := who.TokenFor(c.Request().Context(), samples.Stock())
		if err != nil {
			auth.Refuse(c.Response(), c.Request(), err)
			return nil
		}
		return c.JSON(http.StatusOK, map[string]string{"token": token})
	}
	e.GET("/stock-token", echoauth.AuthorizePerson(auth)(stockToken))
	e.GET("/api/stock-token", echoauth.AuthorizePerson(auth, "orders:read")(stockToken))

	e.GET("/api/orders", echoauth.AuthorizePersonOrSystemUser(auth, "orders:read")(show[teppenauth.Who]))
	e.POST("/api/orders", echoauth.AuthorizePersonOrSystemUser(auth, "orders:read", "orders:write")(show[teppenauth.Who]))
	e.GET("/api/batch", echoauth.AuthorizeSystemUser(auth, "orders:read")(show[teppenauth.SystemUser]))
	e.GET("/api/batch-items", echoauth.AuthorizeSystemUser(auth, "orders:read")(
		func(_ teppenauth.SystemUser, c *echo.Context) error {
			items, err := samples.StockItems(c.Request().Context(), auth, c.QueryParam("system_user_id"))
			if err != nil {
				return err
			}
			return c.JSON(http.StatusOK, items)
		}))

	log.Fatal(e.Start(samples.Address()))
}

func showPerson(who teppenauth.Person, c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]int64{"user_id": who.ID})
}

func show[W teppenauth.Who](who W, c *echo.Context) error {
	return c.JSON(http.StatusOK, samples.Show(who))
}
