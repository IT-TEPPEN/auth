package samples

import (
	"os"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
)

func Stock() teppenauth.OtherAPI {
	return teppenauth.OtherAPI{Identifier: os.Getenv("STOCK_API"), Scopes: []string{"items:read", "items:write"}}
}

func NewSignIn() (*teppenauth.SignIn, error) {
	settings, err := teppenauth.SettingsFromEnvironment()
	if err != nil {
		return nil, err
	}
	sessions, err := OpenSessions(os.Getenv("SESSION_DB"))
	if err != nil {
		return nil, err
	}
	return teppenauth.NewSignIn(settings, sessions, Stock())
}

func NewAPI() (*teppenauth.API, error) {
	settings, err := teppenauth.APISettingsFromEnvironment()
	if err != nil {
		return nil, err
	}
	return teppenauth.NewAPI(settings), nil
}

func Address() string { return "127.0.0.1:" + os.Getenv("PORT") }
