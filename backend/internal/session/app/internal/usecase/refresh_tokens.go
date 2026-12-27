package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// RefreshTokensUsecase issues new tokens for this application from a refresh token. A used refresh
// token stays valid until it expires, so concurrent requests that refresh with the same token all
// succeed. With OIDC_ENABLED, the sign-in must be valid too, and refreshing keeps it going.
type RefreshTokensUsecase struct{ deps RefreshTokensDeps }

type RefreshTokensDeps struct{ TokenIssuerDeps }

type RefreshTokensInput struct {
	RefreshToken string
	SignInKey    string // the sign-in cookie's value
}

type RefreshTokensOutput struct {
	Tokens *Tokens
}

func NewRefreshTokensUsecase(deps RefreshTokensDeps) *RefreshTokensUsecase {
	return &RefreshTokensUsecase{deps: deps}
}

func (u *RefreshTokensUsecase) Run(ctx context.Context, input RefreshTokensInput) (_ RefreshTokensOutput, err error) {
	defer derrors.Wrap(&err, "session.RefreshTokensUsecase.Run")
	issuer := tokenIssuer{deps: u.deps.TokenIssuerDeps}
	aud := domain.DefaultAudience()
	sid, err := issuer.validSession(ctx, input.RefreshToken, aud)
	if err != nil {
		return RefreshTokensOutput{}, err
	}
	if err := issuer.useSignIn(ctx, input.SignInKey, sid.AccountID()); err != nil {
		return RefreshTokensOutput{}, err
	}
	tokens, err := issuer.issueFor(ctx, sid.AccountID(), aud, issuer.refreshSession)
	if err != nil {
		return RefreshTokensOutput{}, err
	}
	return RefreshTokensOutput{Tokens: tokens}, nil
}
