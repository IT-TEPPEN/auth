package httpx

import (
	"context"
	"errors"
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// AuditLog records the operations refused with 403 (ADR-012).
type AuditLog interface {
	Record(ctx context.Context, e audit.Event) error
}

const auditLogKey = "httpx.auditLog"

func withAuditLog(log AuditLog) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(auditLogKey, log)
		c.Next()
	}
}

// recordDenial records err as Denied if a use case refused it with audit.Deny. The request has
// already failed, so a write error is logged and the answer stays 403.
func recordDenial(c *gin.Context, err error) {
	var d *audit.Denial
	if !errors.As(err, &d) {
		return
	}
	log, _ := c.MustGet(auditLogKey).(AuditLog)
	if log == nil {
		slog.ErrorContext(c, "監査ログの記録先がないため、権限がなく断った操作を記録できません", slog.String("action", d.Action))
		return
	}
	actor := audit.AnonymousActor
	if p := PrincipalOf(c); p != nil {
		actor = audit.UserActor(p.AccountID)
	}
	if err := log.Record(c, d.Event(actor)); err != nil {
		slog.ErrorContext(c, "権限がなく断った操作を、監査ログに記録できません", slog.String("action", d.Action), slog.Any("error", err))
	}
}
