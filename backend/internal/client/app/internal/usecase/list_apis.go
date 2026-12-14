package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListAPIsUsecase: a signed-in user lists the APIs (GET /api/v3/apis, ADR-025 §5), for example to
// choose what a system user may call. Identifiers and scopes are not secret.
type ListAPIsUsecase struct{ deps ListAPIsDeps }

type ListAPIsDeps struct {
	APIRepository domain.APIRepository
}

type ListAPIsOutput struct {
	APIs []*domain.API // oldest first, not paged (APIs are registered by hand)
}

func NewListAPIsUsecase(deps ListAPIsDeps) *ListAPIsUsecase { return &ListAPIsUsecase{deps: deps} }

func (u *ListAPIsUsecase) Run(ctx context.Context) (_ ListAPIsOutput, err error) {
	defer derrors.Wrap(&err, "client.ListAPIsUsecase.Run")
	apis, err := u.deps.APIRepository.List(ctx)
	if err != nil {
		return ListAPIsOutput{}, err
	}
	return ListAPIsOutput{APIs: apis}, nil
}
