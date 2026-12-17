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

// keepAPIIdentifiers registers the auth app's own API, or brings it in line with ISSUER_URL
// (ADR-025 §4), and gives the apps' APIs the identifiers of ISSUER_URL (ADR-026 §6). Without
// ISSUER_URL there are no standard-format tokens, so there is nothing to keep. A failure is logged
// and the server starts: no token names an API yet (A4), and the next start tries again.
func keepAPIIdentifiers(ctx context.Context, cfg config.Config, keep *clientapp.KeepSelfAPIUsecase, reissue *clientapp.ReissueIdentifiersUsecase) {
	if cfg.Token.IssuerURL == "" {
		return
	}
	if err := keep.Run(ctx, clientapp.KeepSelfAPIInput{IssuerURL: cfg.Token.IssuerURL, Schemes: identifierSchemes(cfg)}); err != nil {
		slog.ErrorContext(ctx, "認証アプリ自身の API を登録できません", errAttr(err))
	}
	if err := reissue.Run(ctx, clientapp.ReissueIdentifiersInput{IssuerURL: cfg.Token.IssuerURL, Schemes: identifierSchemes(cfg)}); err != nil {
		slog.ErrorContext(ctx, "アプリの API の識別子を払い出し直せません", errAttr(err))
	}
}
