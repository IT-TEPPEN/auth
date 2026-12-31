// Package repository defines the grant context's repositories (implemented in grant/infra).
// It may import only value and model.
package repository

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/grant/domain/internal/model"
)

type TokenGrantRepository interface {
	Create(ctx context.Context, grant *model.TokenGrant) error
	DeleteExpiredBefore(ctx context.Context, t time.Time) error
}
