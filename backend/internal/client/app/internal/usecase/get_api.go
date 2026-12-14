package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// GetAPIUsecase: a signed-in user reads one API (GET /api/v3/apis/{id}, ADR-025 §5).
type GetAPIUsecase struct{ deps GetAPIDeps }

type GetAPIDeps struct {
	APIRepository domain.APIRepository
}

type GetAPIInput struct {
	APIID string // from the path
}

type GetAPIOutput struct {
	API *domain.API
}

func NewGetAPIUsecase(deps GetAPIDeps) *GetAPIUsecase { return &GetAPIUsecase{deps: deps} }

func (u *GetAPIUsecase) Run(ctx context.Context, in GetAPIInput) (_ GetAPIOutput, err error) {
	defer derrors.Wrap(&err, "client.GetAPIUsecase.Run")
	id, err := domain.NewAPIID(in.APIID)
	if err != nil {
		return GetAPIOutput{}, domain.ErrAPINotFound
	}
	api, err := u.deps.APIRepository.Find(ctx, id)
	if err != nil {
		return GetAPIOutput{}, err
	}
	if api == nil {
		return GetAPIOutput{}, domain.ErrAPINotFound
	}
	return GetAPIOutput{API: api}, nil
}
