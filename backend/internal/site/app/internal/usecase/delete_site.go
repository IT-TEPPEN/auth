package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

// DeleteSiteUsecase: an admin deletes a site (DELETE /api/sites/{id}).
type DeleteSiteUsecase struct{ deps DeleteSiteDeps }

type DeleteSiteDeps struct {
	SiteRepository domain.SiteRepository
}

type DeleteSiteInput struct {
	Actor  principal.Principal
	SiteID int64
}

func NewDeleteSiteUsecase(deps DeleteSiteDeps) *DeleteSiteUsecase {
	return &DeleteSiteUsecase{deps: deps}
}

func (u *DeleteSiteUsecase) Run(ctx context.Context, input DeleteSiteInput) (err error) {
	defer derrors.Wrap(&err, "site.DeleteSiteUsecase.Run")
	if !input.Actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedDelete, actionDelete, siteTarget(input.SiteID))
	}
	id, err := domain.NewID(input.SiteID)
	if err != nil {
		return ErrNotFound
	}
	by, err := domain.NewAccountID(input.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.SiteRepository.Delete(ctx, id, func(_ context.Context, site *domain.Site) error {
		site.Delete(by)
		return nil
	})
}
