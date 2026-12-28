package main

import (
	"context"
	"log/slog"
	"time"

	vaultapp "github.com/IT-TEPPEN/auth/internal/vault/app"
)

// alertExpiringItemsInterval is how often every server asks whether today's alerts are written:
// they are written within this long after midnight UTC.
const alertExpiringItemsInterval = time.Hour

// alertExpiringItems runs the use case now and then every interval until ctx ends. Failures are
// logged and the next run tries again.
func alertExpiringItems(ctx context.Context, alert *vaultapp.AlertExpiringItemsInternalUsecase, interval time.Duration) {
	run := func() {
		if err := alert.Run(ctx); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "期限が近い秘密の項目を知らせられません", errAttr(err))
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
