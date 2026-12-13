package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RefreshApplicationTokensUsecase issues new tokens for an audience from one of its refresh tokens.
// The used session stays and a new one with the full lifetime is added.
type RefreshApplicationTokensUsecase struct{ deps RefreshApplicationTokensDeps }

type RefreshApplicationTokensDeps struct{ TokenIssuerDeps }

type RefreshApplicationTokensInput struct {
	RefreshToken string
	Audience     string
}

type RefreshApplicationTokensOutput struct {
	Tokens *Tokens
}

func NewRefreshApplicationTokensUsecase(deps RefreshApplicationTokensDeps) *RefreshApplicationTokensUsecase {
	return &RefreshApplicationTokensUsecase{deps: deps}
}

func (u *RefreshApplicationTokensUsecase) Run(ctx context.Context, input RefreshApplicationTokensInput) (_ RefreshApplicationTokensOutput, err error) {
	defer derrors.Wrap(&err, "session.RefreshApplicationTokensUsecase.Run")
	aud, err := domain.NewAudience(input.Audience)
	if err != nil {
		return RefreshApplicationTokensOutput{}, ErrRefreshSessionNotFound
	}
	issuer := tokenIssuer{deps: u.deps.TokenIssuerDeps}
	sid, err := issuer.validSession(ctx, input.RefreshToken, aud)
	if err != nil {
		return RefreshApplicationTokensOutput{}, err
	}
	tokens, err := issuer.issueFor(ctx, sid.AccountID(), aud, issuer.refreshSession)
	if err != nil {
		return RefreshApplicationTokensOutput{}, err
	}
	return RefreshApplicationTokensOutput{Tokens: tokens}, nil
}
