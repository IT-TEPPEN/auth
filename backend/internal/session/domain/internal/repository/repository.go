// Package repository defines the session repository (implemented in session/infra). It may import only model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
)

type Repository interface {
	Save(ctx context.Context, s model.RefreshSession) error
	Exists(ctx context.Context, id model.RefreshSessionID) (bool, error)
	Delete(ctx context.Context, id model.RefreshSessionID) error
}
