package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IssueApplicationTokensUsecase issues tokens that another application (audience) accepts. The
// refresh session is a short handoff: the application is expected to refresh it right away. With
// OIDC_ENABLED, the sign-in must be valid; the tokens handed over do not depend on it afterwards
// (ADR-027 §4).
type IssueApplicationTokensUsecase struct{ deps IssueApplicationTokensDeps }

type IssueApplicationTokensDeps struct {
	TokenIssuerDeps
	// ApplicationAllowlist: the applications that may receive tokens (empty: all of them).
	ApplicationAllowlist domain.ApplicationAllowlist
}

type IssueApplicationTokensInput struct {
	AccountID int64
	Audience  string
	SignInKey string // the sign-in cookie's value
}

type IssueApplicationTokensOutput struct {
	Tokens *Tokens
}

func NewIssueApplicationTokensUsecase(deps IssueApplicationTokensDeps) *IssueApplicationTokensUsecase {
	return &IssueApplicationTokensUsecase{deps: deps}
}

func (u *IssueApplicationTokensUsecase) Run(ctx context.Context, input IssueApplicationTokensInput) (_ IssueApplicationTokensOutput, err error) {
	defer derrors.Wrap(&err, "session.IssueApplicationTokensUsecase.Run")
	aud, err := domain.NewApplicationAudience(input.Audience)
	if err != nil {
		return IssueApplicationTokensOutput{}, err
	}
	if !u.deps.ApplicationAllowlist.Allows(aud) {
		return IssueApplicationTokensOutput{}, domain.ErrInvalidApplicationAudience
	}
	id, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return IssueApplicationTokensOutput{}, err
	}
	subject, err := u.deps.SubjectReaderPort.Subject(ctx, id)
	if err != nil {
		return IssueApplicationTokensOutput{}, err
	}
	if subject == nil || !subject.Initialized() {
		return IssueApplicationTokensOutput{}, ErrNotInitialized
	}
	issuer := tokenIssuer{deps: u.deps.TokenIssuerDeps}
	if err := issuer.useSignIn(ctx, input.SignInKey, id); err != nil {
		return IssueApplicationTokensOutput{}, err
	}
	tokens, err := issuer.issueFor(ctx, id, aud, func(sid domain.RefreshSessionID) (domain.RefreshSession, error) {
		return domain.NewHandoffSession(sid, issuer.now())
	})
	if err != nil {
		return IssueApplicationTokensOutput{}, err
	}
	return IssueApplicationTokensOutput{Tokens: tokens}, nil
}
