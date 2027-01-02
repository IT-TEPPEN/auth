package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// StartSignInUsecase issues a user's tokens for this application once the password is accepted (at
// sign-in, sign-up and a change of the password) and, with OIDC_ENABLED, starts a sign-in (ADR-027 §3).
type StartSignInUsecase struct{ deps StartSignInDeps }

type StartSignInDeps struct{ TokenIssuerDeps }

type StartSignInInput struct {
	AccountID int64
}

type StartSignInOutput struct {
	Tokens *Tokens
	// SignInKey is the value of the sign-in cookie; empty without OIDC_ENABLED.
	SignInKey string
}

func NewStartSignInUsecase(deps StartSignInDeps) *StartSignInUsecase {
	return &StartSignInUsecase{deps: deps}
}

func (u *StartSignInUsecase) Run(ctx context.Context, input StartSignInInput) (_ StartSignInOutput, err error) {
	defer derrors.Wrap(&err, "session.StartSignInUsecase.Run")
	id, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return StartSignInOutput{}, err
	}
	issuer := tokenIssuer{deps: u.deps.TokenIssuerDeps}
	tokens, err := issuer.issueFor(ctx, id, domain.DefaultAudience(), issuer.refreshSession)
	if err != nil {
		return StartSignInOutput{}, err
	}
	key, err := issuer.startSignIn(ctx, id)
	if err != nil {
		return StartSignInOutput{}, err
	}
	return StartSignInOutput{Tokens: tokens, SignInKey: key}, nil
}
