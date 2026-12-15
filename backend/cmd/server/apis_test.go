package main

import (
	"testing"

	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

func TestIdentifierSchemesFollowTheHTTPSetting(t *testing.T) {
	for _, tc := range []struct {
		env       string
		allowHTTP bool
		want      clientdomain.Schemes
	}{
		{config.Production, false, clientdomain.HTTPSOnly},
		{config.Production, true, clientdomain.HTTPOrHTTPS},
		{config.Development, false, clientdomain.HTTPOrHTTPS},
	} {
		if got := identifierSchemes(config.Config{Env: tc.env, AllowHTTPURLs: tc.allowHTTP}); got != tc.want {
			t.Errorf("APP_ENV=%s ALLOW_HTTP_URLS=%v: %+v", tc.env, tc.allowHTTP, got)
		}
	}
}
