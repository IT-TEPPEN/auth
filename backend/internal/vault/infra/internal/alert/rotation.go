package alert

import (
	"context"
	"log/slog"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// RotationEvent is the event of every line LogRotationAlert writes.
const RotationEvent = "secret_rotation_failed"

type LogRotationAlert struct{}

func NewLogRotationAlert() *LogRotationAlert { return &LogRotationAlert{} }

func (LogRotationAlert) Alert(ctx context.Context, item *domain.Item, cause error) (err error) {
	defer derrors.Wrap(&err, "vault.LogRotationAlert.Alert")
	slog.ErrorContext(ctx, "秘密を自動で入れ替えられませんでした", slog.String("event", RotationEvent),
		slog.String("item_id", item.ID().String()), slog.String("item_name", item.Name().String()),
		slog.String("group_id", item.GroupID().String()), slog.String("kind", item.Kind().String()), slog.Any("error", cause))
	return nil
}
