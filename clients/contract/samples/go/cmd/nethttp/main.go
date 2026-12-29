package main

import (
	"encoding/json"
	"log"
	"net/http"

	samples "github.com/IT-TEPPEN/auth/clients/contract/samples/go"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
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

	mux := http.NewServeMux()
	signIn.AddRoutes(mux)

	mux.Handle("GET /orders", signIn.Require(http.HandlerFunc(showUser)))
	mux.Handle("POST /orders", signIn.Require(http.HandlerFunc(showUser)))
	mux.HandleFunc("GET /stock-token", func(w http.ResponseWriter, r *http.Request) {
		token, err := signIn.APIToken(r, samples.Stock())
		if err != nil {
			signIn.Refuse(w, r, err)
			return
		}
		show(w, map[string]string{"token": token})
	})

	mux.Handle("GET /api/orders", api.RequireScopes("orders:read")(http.HandlerFunc(showCaller)))
	mux.Handle("POST /api/orders", api.RequireScopes("orders:read", "orders:write")(http.HandlerFunc(showCaller)))

	log.Fatal(http.ListenAndServe(samples.Address(), mux))
}

func showUser(w http.ResponseWriter, r *http.Request) {
	show(w, map[string]int64{"user_id": teppenauth.UserFrom(r.Context()).ID})
}

func showCaller(w http.ResponseWriter, r *http.Request) {
	show(w, teppenauth.CallerFrom(r.Context()))
}

func show(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print(err)
	}
}
