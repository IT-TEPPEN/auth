package samples

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
)

func Stock() teppenauth.OtherAPI {
	return teppenauth.OtherAPI{Identifier: os.Getenv("STOCK_API"), Scopes: []string{"items:read", "items:write"}}
}

func NewAuth() *teppenauth.Auth {
	sessions, err := OpenSessions(os.Getenv("SESSION_DB"))
	if err != nil {
		log.Fatal(err)
	}
	auth, err := teppenauth.New(teppenauth.Options{
		SessionStore: sessions,
		KeyStore:     teppenauth.FileKeyStore(os.Getenv("KEY_FILE")),
		OtherAPIs:    []teppenauth.OtherAPI{Stock()},
	})
	if err != nil {
		log.Fatal(err)
	}
	return auth
}

func Address() string { return "127.0.0.1:" + os.Getenv("PORT") }

// StockItems are those of STOCK_URL, called as a system user of the sample.
func StockItems(ctx context.Context, auth *teppenauth.Auth, systemUserID string) (items any, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, os.Getenv("STOCK_URL"), nil)
	if err != nil {
		return nil, err
	}
	res, err := auth.ClientAs(systemUserID, Stock().Identifier).Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	return items, json.NewDecoder(res.Body).Decode(&items)
}

// Show is what the samples answer about who makes a request.
func Show(who teppenauth.Who) map[string]any {
	shown := map[string]any{"client_id": nil, "user_id": nil, "system_user_id": nil, "scopes": []string{}, "jti": nil}
	switch who := who.(type) {
	case teppenauth.Person:
		shown["user_id"] = who.ID
		if who.ClientID != "" {
			shown["client_id"], shown["scopes"], shown["jti"] = who.ClientID, who.Scopes, who.JTI
		}
	case teppenauth.SystemUser:
		shown["system_user_id"] = who.ID
		shown["client_id"], shown["scopes"], shown["jti"] = who.ClientID, who.Scopes, who.JTI
	}
	return shown
}
