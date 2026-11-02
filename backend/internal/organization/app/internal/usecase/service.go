// Package usecase holds the organization use cases. For now it only reads names for session's token claims.
// It may import only port.
package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/app/internal/port"
)

type Service struct{ names port.NameReader }

func NewService(names port.NameReader) *Service { return &Service{names: names} }

func (s *Service) Names(ctx context.Context, id int64) (*port.Names, error) {
	return s.names.Names(ctx, id)
}
