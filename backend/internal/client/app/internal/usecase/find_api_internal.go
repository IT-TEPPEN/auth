package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindAPIInternalUsecase: another context reads the API a token is asked for (ADR-025 §2): the
// session context, before it issues one.
type FindAPIInternalUsecase struct{ deps FindAPIInternalDeps }

type FindAPIInternalDeps struct {
	APIRepository domain.APIRepository
	IssuerURL     domain.IssuerURL
}

type FindAPIInternalInput struct {
	Identifier string
}

type FindAPIInternalOutput struct {
	API *domain.API // nil if no API has the identifier
}

func NewFindAPIInternalUsecase(deps FindAPIInternalDeps) *FindAPIInternalUsecase {
	return &FindAPIInternalUsecase{deps: deps}
}

func (u *FindAPIInternalUsecase) Run(ctx context.Context, in FindAPIInternalInput) (_ FindAPIInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.FindAPIInternalUsecase.Run")
	id, ok := u.deps.IssuerURL.APIOf(in.Identifier)
	if !ok {
		return FindAPIInternalOutput{}, nil
	}
	api, err := u.deps.APIRepository.Find(ctx, id)
	return FindAPIInternalOutput{API: api}, err
}
