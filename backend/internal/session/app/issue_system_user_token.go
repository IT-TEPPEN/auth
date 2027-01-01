package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IssueSystemUserTokenUsecase: an approved app gets a standard-format access token as one of its
// system users, for one API, with an assertion it signs (POST /oauth2/token, ADR-026 §8).
type IssueSystemUserTokenUsecase struct{ deps IssueSystemUserTokenDeps }

type IssueSystemUserTokenDeps struct {
	TokenAssertionPort           TokenAssertionPort
	SystemUserPort               SystemUserPort
	APIPort                      APIPort
	StandardAccessTokenCodecPort StandardAccessTokenCodecPort
	AuditLogPort                 AuditLogPort
	AccessTokenLifetime          domain.AccessTokenLifetime
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type IssueSystemUserTokenInput struct {
	Assertion string
	Resource  string // the API's identifier
	Scope     string // space-separated; empty for every scope the system user can use at the API
}

type IssueSystemUserTokenOutput struct {
	AccessToken string
	Token       domain.StandardAccessToken
}

func NewIssueSystemUserTokenUsecase(deps IssueSystemUserTokenDeps) *IssueSystemUserTokenUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &IssueSystemUserTokenUsecase{deps: deps}
}

// Run returns ErrInvalidAssertion, ErrSystemUserNotUsable, ErrUnknownResource or ErrScopeNotAssigned
// for a request it refuses. All but the first are recorded: the app is known by then.
func (u *IssueSystemUserTokenUsecase) Run(ctx context.Context, in IssueSystemUserTokenInput) (_ IssueSystemUserTokenOutput, err error) {
	defer derrors.Wrap(&err, "session.IssueSystemUserTokenUsecase.Run")
	assertion, err := u.deps.TokenAssertionPort.Check(ctx, in.Assertion)
	if err != nil {
		return IssueSystemUserTokenOutput{}, err
	}
	request := newSystemUserTokenRequest(assertion, in.Resource, in.Scope)
	scopes, err := u.scopesFor(ctx, request)
	if err != nil {
		return IssueSystemUserTokenOutput{}, request.refused(ctx, err, u.deps.AuditLogPort)
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return IssueSystemUserTokenOutput{}, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return IssueSystemUserTokenOutput{}, err
	}
	token, err := domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject: request.subject, Client: request.app, Audience: request.audience, Scopes: scopes,
		ID: id, IssuedAt: u.deps.Now(), Lifetime: u.deps.AccessTokenLifetime,
	})
	if err != nil {
		return IssueSystemUserTokenOutput{}, err
	}
	signed, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, token)
	if err != nil {
		return IssueSystemUserTokenOutput{}, err
	}
	// A token that cannot be recorded is not handed out.
	if err := u.deps.AuditLogPort.Record(ctx, systemUserTokenIssued(token)); err != nil {
		return IssueSystemUserTokenOutput{}, err
	}
	return IssueSystemUserTokenOutput{AccessToken: signed, Token: token}, nil
}

// tokenIDLength gives a jti of more than 128 bits, which never repeats.
const tokenIDLength = 22

func (u *IssueSystemUserTokenUsecase) scopesFor(ctx context.Context, r systemUserTokenRequest) (domain.ScopeSet, error) {
	usable, err := r.usableScopes(ctx, u.deps.SystemUserPort, u.deps.APIPort)
	switch {
	case err != nil:
		return domain.ScopeSet{}, err
	case r.badScope:
		return domain.ScopeSet{}, ErrScopeNotAssigned
	case r.everyScope:
		return usable, nil
	}
	for _, scope := range r.scopes.Scopes() {
		if !usable.Contains(scope) {
			return domain.ScopeSet{}, ErrScopeNotAssigned
		}
	}
	return r.scopes, nil
}
