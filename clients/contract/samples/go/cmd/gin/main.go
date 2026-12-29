package main

import (
	"log"
	"net/http"

	samples "github.com/IT-TEPPEN/auth/clients/contract/samples/go"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
	ginauth "github.com/IT-TEPPEN/auth/clients/gin-auth"
	"github.com/gin-gonic/gin"
)

func main() {
	auth := samples.NewAuth()
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	ginauth.AddRoutes(r, auth)

	r.GET("/orders", ginauth.AuthorizePerson(auth)(showPerson))
	r.POST("/orders", ginauth.AuthorizePerson(auth)(showPerson))

	stockToken := func(who teppenauth.Person, c *gin.Context) {
		token, err := who.TokenFor(c.Request.Context(), samples.Stock())
		if err != nil {
			auth.Refuse(c.Writer, c.Request, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token})
	}
	r.GET("/stock-token", ginauth.AuthorizePerson(auth)(stockToken))
	r.GET("/api/stock-token", ginauth.AuthorizePerson(auth, "orders:read")(stockToken))

	r.GET("/api/orders", ginauth.AuthorizePersonOrSystemUser(auth, "orders:read")(show[teppenauth.Who]))
	r.POST("/api/orders", ginauth.AuthorizePersonOrSystemUser(auth, "orders:read", "orders:write")(show[teppenauth.Who]))
	r.GET("/api/batch", ginauth.AuthorizeSystemUser(auth, "orders:read")(show[teppenauth.SystemUser]))
	r.GET("/api/batch-items", ginauth.AuthorizeSystemUser(auth, "orders:read")(
		func(_ teppenauth.SystemUser, c *gin.Context) {
			items, err := samples.StockItems(c.Request.Context(), auth, c.Query("system_user_id"))
			if err != nil {
				_ = c.AbortWithError(http.StatusInternalServerError, err)
				return
			}
			c.JSON(http.StatusOK, items)
		}))

	log.Fatal(r.Run(samples.Address()))
}

func showPerson(who teppenauth.Person, c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user_id": who.ID})
}

func show[W teppenauth.Who](who W, c *gin.Context) { c.JSON(http.StatusOK, samples.Show(who)) }
