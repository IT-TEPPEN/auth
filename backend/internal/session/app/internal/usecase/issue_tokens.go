package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IssueTokensUsecase issues a signed-in user's tokens for this application again, so that they
// carry a change (the verified email). The sign-in stays the same.
type IssueTokensUsecase struct{ deps IssueTokensDeps }

type IssueTokensDeps struct{ TokenIssuerDeps }

type IssueTokensInput struct {
	AccountID int64
}

type IssueTokensOutput struct {
	Tokens *Tokens
}

func NewIssueTokensUsecase(deps IssueTokensDeps) *IssueTokensUsecase {
	return &IssueTokensUsecase{deps: deps}
}

func (u *IssueTokensUsecase) Run(ctx context.Context, input IssueTokensInput) (_ IssueTokensOutput, err error) {
	defer derrors.Wrap(&err, "session.IssueTokensUsecase.Run")
	id, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return IssueTokensOutput{}, err
	}
	issuer := tokenIssuer{deps: u.deps.TokenIssuerDeps}
	tokens, err := issuer.issueFor(ctx, id, domain.DefaultAudience(), issuer.refreshSession)
	if err != nil {
		return IssueTokensOutput{}, err
	}
	return IssueTokensOutput{Tokens: tokens}, nil
}
