package main

import (
	"context"
	"log/slog"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

// identifierSchemes allows http identifiers where the settings allow http URLs (ADR-025 §2).
func identifierSchemes(cfg config.Config) clientdomain.Schemes {
	if cfg.HTTPAllowed() {
		return clientdomain.HTTPOrHTTPS
	}
	return clientdomain.HTTPSOnly
}

// keepSelfAPI registers the auth app's own API, or brings it in line with ISSUER_URL (ADR-025 §4).
// Without ISSUER_URL there are no standard-format tokens, so there is nothing to register. A failure
// is logged and the server starts: no token names the API yet (A4), and the next start tries again.
func keepSelfAPI(ctx context.Context, cfg config.Config, keep *clientapp.KeepSelfAPIUsecase) {
	if cfg.Token.IssuerURL == "" {
		return
	}
	if err := keep.Run(ctx, clientapp.KeepSelfAPIInput{IssuerURL: cfg.Token.IssuerURL, Schemes: identifierSchemes(cfg)}); err != nil {
		slog.ErrorContext(ctx, "認証アプリ自身の API を登録できません", errAttr(err))
	}
}
