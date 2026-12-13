// Package repository defines the audit event reader (implemented in audit/infra). It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/audit/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/audit/domain/internal/value"
)

// AuditEventRepository only reads: events are written through each context's AuditLogPort.
type AuditEventRepository interface {
	// Find returns at most limit events, newest first.
	Find(ctx context.Context, f value.Filter, limit int) ([]*model.Entry, error)
}
