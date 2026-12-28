package main

import (
	"context"
	"log/slog"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

// urlSchemes are what the settings allow for the URLs of ISSUER_URL, the API identifiers and the apps.
func urlSchemes(cfg config.Config) clientdomain.Schemes {
	if cfg.HTTPAllowed() {
		return clientdomain.HTTPOrHTTPS
	}
	return clientdomain.HTTPSOnly
}

// keepSelfAPIs registers the auth app's own APIs, or brings them in line with the code (ADR-025 §4):
// the secrets service's only while SECRETS_ENABLED is on. A failure is logged and the server starts;
// the next start tries again.
func keepSelfAPIs(ctx context.Context, keep *clientapp.KeepSelfAPIInternalUsecase, secretsEnabled bool) {
	apis := []clientdomain.APIID{clientdomain.SelfAPIID}
	if secretsEnabled {
		apis = append(apis, clientdomain.SecretsAPIID)
	}
	for _, api := range apis {
		if err := keep.Run(ctx, clientapp.KeepSelfAPIInternalInput{APIID: api.String()}); err != nil {
			slog.ErrorContext(ctx, "認証アプリ自身の API を登録できません", slog.String("api_id", api.String()), errAttr(err))
		}
	}
}
