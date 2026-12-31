package app

import (
	"context"
	"encoding/json"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IssueTokenGrantUsecase: an approved app, as one of its system users, gets a token to hand to someone
// else, who may do at one API only what the app writes here (POST /oauth2/token with
// authorization_details, ADR-015).
type IssueTokenGrantUsecase struct{ deps IssueTokenGrantDeps }

type IssueTokenGrantDeps struct {
	TokenAssertionPort           TokenAssertionPort
	SystemUserPort               SystemUserPort
	APIPort                      APIPort
	TokenGrantPort               TokenGrantPort
	StandardAccessTokenCodecPort StandardAccessTokenCodecPort
	AuditLogPort                 AuditLogPort
	// AccessTokenLifetime is for an app that asks for none.
	AccessTokenLifetime domain.AccessTokenLifetime
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type IssueTokenGrantInput struct {
	Assertion            string
	Resource             string        // the API's identifier
	AuthorizationDetails string        // JSON
	ExpiresIn            time.Duration // zero if the app asks for none
}

type IssueTokenGrantOutput struct {
	AccessToken string
	Token       domain.StandardAccessToken
}

func NewIssueTokenGrantUsecase(deps IssueTokenGrantDeps) *IssueTokenGrantUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &IssueTokenGrantUsecase{deps: deps}
}

// Run returns ErrInvalidAssertion, ErrSystemUserNotUsable, ErrUnknownResource or ErrScopeNotAssigned as
// IssueSystemUserTokenUsecase does, and domain.ErrInvalidAccessTokenLifetime or
// ErrInvalidAuthorizationDetails for a request the app must write otherwise.
func (u *IssueTokenGrantUsecase) Run(ctx context.Context, in IssueTokenGrantInput) (_ IssueTokenGrantOutput, err error) {
	defer derrors.Wrap(&err, "session.IssueTokenGrantUsecase.Run")
	assertion, err := u.deps.TokenAssertionPort.Check(ctx, in.Assertion)
	if err != nil {
		return IssueTokenGrantOutput{}, err
	}
	request := newSystemUserTokenRequest(assertion, in.Resource, "")
	if _, err := request.usableScopes(ctx, u.deps.SystemUserPort, u.deps.APIPort); err != nil {
		return IssueTokenGrantOutput{}, request.refused(ctx, err, u.deps.AuditLogPort)
	}
	token, err := u.newToken(request, in.ExpiresIn)
	if err != nil {
		return IssueTokenGrantOutput{}, err
	}
	signed, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, token)
	if err != nil {
		return IssueTokenGrantOutput{}, err
	}
	// A token whose grant cannot be kept or recorded is not handed out.
	if err := u.deps.TokenGrantPort.Create(ctx, token, in.AuthorizationDetails); err != nil {
		return IssueTokenGrantOutput{}, err
	}
	if err := u.deps.AuditLogPort.Record(ctx, tokenGrantIssued(token, in.AuthorizationDetails)); err != nil {
		return IssueTokenGrantOutput{}, err
	}
	return IssueTokenGrantOutput{AccessToken: signed, Token: token}, nil
}

// newToken has no scopes: an API that does not ask what the token allows refuses it, instead of
// allowing more than the app wrote.
func (u *IssueTokenGrantUsecase) newToken(r systemUserTokenRequest, expiresIn time.Duration) (domain.StandardAccessToken, error) {
	lifetime := u.deps.AccessTokenLifetime
	if expiresIn != 0 {
		var err error
		if lifetime, err = domain.NewAccessTokenLifetime(expiresIn); err != nil {
			return domain.StandardAccessToken{}, err
		}
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return domain.StandardAccessToken{}, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return domain.StandardAccessToken{}, err
	}
	return domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject: r.subject, Client: r.app, Audience: r.audience, ID: id, IssuedAt: u.deps.Now(), Lifetime: lifetime,
	})
}

func tokenGrantIssued(token domain.StandardAccessToken, authorizationDetails string) audit.Event {
	event := systemUserTokenIssued(token)
	delete(event.Details, "scope")
	event.Details["authorization_details"] = json.RawMessage(authorizationDetails)
	event.Details["expires_at"] = token.ExpiresAt()
	return event
}
