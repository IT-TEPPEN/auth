package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain"
)

// load returns domain.ErrNotFound for an ID that cannot exist.
func load(ctx context.Context, organizations domain.OrganizationRepository, id int64) (*domain.Hierarchy, domain.ID, error) {
	organizationID, err := domain.NewID(id)
	if err != nil {
		return nil, organizationID, domain.ErrNotFound
	}
	hierarchy, err := organizations.Load(ctx)
	return hierarchy, organizationID, err
}
