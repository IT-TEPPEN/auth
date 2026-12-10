package main

import (
	"context"
	"log/slog"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/awskms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"
)

// standardTokens are the standard-format keys and access tokens (ADR-020, ADR-021). Nothing
// issues them yet: A4 (client_credentials) and B (OIDC) will, and B1 serves the JWKS from keys.
type standardTokens struct {
	keys   *sessionapp.CurrentKeys
	tokens *sessioninfra.StandardAccessTokens
}

// newStandardTokens returns nil when the standard format is off: it needs ISSUER_URL and a master
// key (KMS_KEY_ID, or LOCAL_KMS_KEY in development). config.Check has verified the values.
func newStandardTokens(ctx context.Context, cfg config.Config, db *database.DB, auditLog sessionapp.AuditLog) (*standardTokens, error) {
	if cfg.Token.IssuerURL == "" || (cfg.KMS.KeyID == "" && cfg.KMS.LocalKey == "") {
		slog.Info("標準形式のトークンは使いません（ISSUER_URL と、KMS_KEY_ID か LOCAL_KMS_KEY が要ります）")
		return nil, nil
	}
	keyService, err := newKeyService(ctx, cfg.KMS)
	if err != nil {
		return nil, err
	}
	envelope, err := kms.NewEnvelope(keyService)
	if err != nil {
		return nil, err
	}
	keys := sessionapp.NewSigningKeys(sessionapp.SigningKeyDeps{
		Tx: db, Locker: db, Audit: auditLog,
		Keys:  sessioninfra.NewSigningKeys(db),
		Pairs: sessioninfra.NewSigningKeyPairs(db, envelope),
	}).Current(sessiondomain.StandardAccessTokenKeys)
	tokens, err := sessioninfra.NewStandardAccessTokens(keys, cfg.Token.IssuerURL)
	if err != nil {
		return nil, err
	}
	// Make and open the keys now, so that a wrong KMS setting shows in the log at startup. The
	// server still starts: the legacy tokens and the screens do not need these keys.
	if _, err := keys.Signer(ctx); err != nil {
		slog.Error("標準形式の署名の鍵を用意できません。KMS の設定と権限を確かめてください", slog.Any("error", err))
	}
	return &standardTokens{keys: keys, tokens: tokens}, nil
}

// newKeyService picks the master key; only cmd/server and config may import its implementations.
func newKeyService(ctx context.Context, c config.KMSConfig) (kms.KeyService, error) {
	if c.KeyID != "" {
		return awskms.New(ctx, c.KeyID)
	}
	key, err := local.ParseKey(c.LocalKey)
	if err != nil {
		return nil, err
	}
	return local.New(key)
}
