// Package alert writes the lines that the alarms count (ADR-012 §6): CloudWatch Logs metric filters
// match event and level.
package alert

import (
	"context"
	"log/slog"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// ExpiryEvent is the event of every line LogExpiryAlert writes.
const ExpiryEvent = "secret_expiry"

// LogExpiryAlert writes a warning for an expiring item and an error for an expired one.
type LogExpiryAlert struct{}

func NewLogExpiryAlert() *LogExpiryAlert { return &LogExpiryAlert{} }

func (LogExpiryAlert) Alert(ctx context.Context, item *domain.Item, state domain.ExpiryState) (err error) {
	defer derrors.Wrap(&err, "vault.LogExpiryAlert.Alert")
	level, msg := slog.LevelWarn, "秘密の期限が近い項目があります"
	if state == domain.ExpiryExpired {
		level, msg = slog.LevelError, "秘密の期限が切れた項目があります"
	}
	slog.Log(ctx, level, msg, slog.String("event", ExpiryEvent), slog.String("expiry", state.String()),
		slog.String("item_id", item.ID().String()), slog.String("item_name", item.Name().String()),
		slog.String("group_id", item.GroupID().String()), slog.String("kind", item.Kind().String()),
		slog.Time("expires_at", *item.ExpiresAt()))
	return nil
}
