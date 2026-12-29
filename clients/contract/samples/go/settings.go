package samples

import (
	"log"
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
