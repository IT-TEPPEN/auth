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
	signIn, err := samples.NewSignIn()
	if err != nil {
		log.Fatal(err)
	}
	api, err := samples.NewAPI()
	if err != nil {
		log.Fatal(err)
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	ginauth.AddRoutes(r, signIn)

	people := r.Group("/", ginauth.Middleware(signIn.Require))
	people.GET("/orders", showUser)
	people.POST("/orders", showUser)
	people.GET("/stock-token", func(c *gin.Context) {
		token, err := signIn.APIToken(c.Request, samples.Stock())
		if err != nil {
			signIn.Refuse(c.Writer, c.Request, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token})
	})

	r.GET("/api/orders", ginauth.Middleware(api.RequireScopes("orders:read")), showCaller)
	r.POST("/api/orders", ginauth.Middleware(api.RequireScopes("orders:read", "orders:write")), showCaller)

	log.Fatal(r.Run(samples.Address()))
}

func showUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user_id": teppenauth.UserFrom(c.Request.Context()).ID})
}

func showCaller(c *gin.Context) {
	c.JSON(http.StatusOK, teppenauth.CallerFrom(c.Request.Context()))
}
