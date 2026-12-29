package main

import (
	"encoding/json"
	"log"
	"net/http"

	samples "github.com/IT-TEPPEN/auth/clients/contract/samples/go"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
)

func main() {
	auth := samples.NewAuth()
	mux := http.NewServeMux()
	auth.AddRoutes(mux)

	mux.Handle("GET /orders", auth.AuthorizePerson()(showPerson))
	mux.Handle("POST /orders", auth.AuthorizePerson()(showPerson))

	stockToken := func(who teppenauth.Person, w http.ResponseWriter, r *http.Request) {
		token, err := who.TokenFor(r.Context(), samples.Stock())
		if err != nil {
			auth.Refuse(w, r, err)
			return
		}
		show(w, map[string]string{"token": token})
	}
	mux.Handle("GET /stock-token", auth.AuthorizePerson()(stockToken))
	mux.Handle("GET /api/stock-token", auth.AuthorizePerson("orders:read")(stockToken))

	mux.Handle("GET /api/orders", auth.AuthorizePersonOrSystemUser("orders:read")(showWho))
	mux.Handle("POST /api/orders", auth.AuthorizePersonOrSystemUser("orders:read", "orders:write")(showWho))
	mux.Handle("GET /api/batch", auth.AuthorizeSystemUser("orders:read")(showSystemUser))
	mux.Handle("GET /api/batch-items", auth.AuthorizeSystemUser("orders:read")(
		func(_ teppenauth.SystemUser, w http.ResponseWriter, r *http.Request) {
			items, err := samples.StockItems(r.Context(), auth, r.FormValue("system_user_id"))
			if err != nil {
				auth.Refuse(w, r, err)
				return
			}
			show(w, items)
		}))

	log.Fatal(http.ListenAndServe(samples.Address(), mux))
}

func showPerson(who teppenauth.Person, w http.ResponseWriter, _ *http.Request) {
	show(w, map[string]int64{"user_id": who.ID})
}

func showSystemUser(who teppenauth.SystemUser, w http.ResponseWriter, r *http.Request) {
	showWho(who, w, r)
}

func showWho(who teppenauth.Who, w http.ResponseWriter, _ *http.Request) { show(w, samples.Show(who)) }

func show(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print(err)
	}
}
