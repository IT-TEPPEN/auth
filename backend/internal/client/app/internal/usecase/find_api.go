package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindAPIUsecase: another context reads the API a token is asked for (ADR-025 §2): the
// session context, before it issues one.
type FindAPIUsecase struct{ deps FindAPIDeps }

type FindAPIDeps struct {
	APIRepository domain.APIRepository
	IssuerURL     domain.IssuerURL
}

type FindAPIInput struct {
	Identifier string
}

type FindAPIOutput struct {
	API *domain.API // nil if no API has the identifier
}

func NewFindAPIUsecase(deps FindAPIDeps) *FindAPIUsecase {
	return &FindAPIUsecase{deps: deps}
}

func (u *FindAPIUsecase) Run(ctx context.Context, in FindAPIInput) (_ FindAPIOutput, err error) {
	defer derrors.Wrap(&err, "client.FindAPIUsecase.Run")
	id, ok := u.deps.IssuerURL.APIOf(in.Identifier)
	if !ok {
		return FindAPIOutput{}, nil
	}
	api, err := u.deps.APIRepository.Find(ctx, id)
	return FindAPIOutput{API: api}, err
}
