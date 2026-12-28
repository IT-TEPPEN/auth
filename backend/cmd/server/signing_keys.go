package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/awskms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
)

// keepSigningKeysInterval is how often every server checks the standard-format signing keys
// (ADR-021 §3).
const keepSigningKeysInterval = time.Minute

// masterKeyEnvelope seals with the master key that cfg names: AWS KMS (KMS_KEY_ID for the signing
// keys, SECRETS_KMS_KEY_ID for the secrets) or the local key (LOCAL_KMS_KEY, development only). It is
// nil when neither is set.
func masterKeyEnvelope(ctx context.Context, cfg config.KMSConfig) (*kms.Envelope, error) {
	var keys kms.KeyService
	switch {
	case cfg.KeyID != "":
		aws, err := awskms.New(ctx, cfg.KeyID)
		if err != nil {
			return nil, err
		}
		keys = aws
	case cfg.LocalKey != "":
		masterKey, err := local.ParseKey(cfg.LocalKey)
		if err != nil {
			return nil, err
		}
		l, err := local.New(masterKey)
		if err != nil {
			return nil, err
		}
		keys = l
	default:
		return nil, nil
	}
	return kms.NewEnvelope(keys)
}

type reloadable interface {
	Reload(ctx context.Context) error
}

// keepSigningKeys runs the use case and reloads keys, now and then every interval until ctx ends.
// Failures are logged and the server keeps running: the legacy tokens and the screens do not use
// these keys, and the next run tries again.
func keepSigningKeys(ctx context.Context, keep *sessionapp.KeepSigningKeysInternalUsecase, keys reloadable, interval time.Duration) {
	run := func() {
		_, err := keep.Run(ctx, sessionapp.KeepSigningKeysInternalInput{Purpose: sessiondomain.StandardAccessTokenKeys.String()})
		if err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "標準形式の署名の鍵を用意できません", errAttr(err))
		}
		// Also after a failure to add a key: the stored ones still change (e.g. a revocation).
		if err := keys.Reload(ctx); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "標準形式の署名の鍵を読み直せません", errAttr(err))
		}
	}
	run()
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}
