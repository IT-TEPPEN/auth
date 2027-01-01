package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IssueTemporaryTokenUsecase: an approved app, as one of its system users, gets a token to hand to
// someone else, who may do at one API only what the app writes here (POST /oauth2/token with
// authorization_details, ADR-015).
type IssueTemporaryTokenUsecase struct{ deps IssueTemporaryTokenDeps }

type IssueTemporaryTokenDeps struct {
	TokenAssertionPort           TokenAssertionPort
	SystemUserPort               SystemUserPort
	APIPort                      APIPort
	TemporaryTokenRepository     domain.TemporaryTokenRepository
	StandardAccessTokenCodecPort StandardAccessTokenCodecPort
	AuditLogPort                 AuditLogPort
	// AccessTokenLifetime is for an app that asks for none.
	AccessTokenLifetime domain.AccessTokenLifetime
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type IssueTemporaryTokenInput struct {
	Assertion            string
	Resource             string        // the API's identifier
	AuthorizationDetails string        // JSON
	ExpiresIn            time.Duration // zero if the app asks for none
}

type IssueTemporaryTokenOutput struct {
	AccessToken string
	Token       *domain.TemporaryToken
}

func NewIssueTemporaryTokenUsecase(deps IssueTemporaryTokenDeps) *IssueTemporaryTokenUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &IssueTemporaryTokenUsecase{deps: deps}
}

// Run returns ErrInvalidAssertion, ErrSystemUserNotUsable, ErrUnknownResource or ErrScopeNotAssigned as
// IssueSystemUserTokenUsecase does, and domain.ErrInvalidAccessTokenLifetime or
// domain.ErrInvalidAuthorizationDetails for a request the app must write otherwise.
func (u *IssueTemporaryTokenUsecase) Run(ctx context.Context, in IssueTemporaryTokenInput) (_ IssueTemporaryTokenOutput, err error) {
	defer derrors.Wrap(&err, "session.IssueTemporaryTokenUsecase.Run")
	assertion, err := u.deps.TokenAssertionPort.Check(ctx, in.Assertion)
	if err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	request := newSystemUserTokenRequest(assertion, in.Resource, "")
	if _, err := request.usableScopes(ctx, u.deps.SystemUserPort, u.deps.APIPort); err != nil {
		return IssueTemporaryTokenOutput{}, request.refused(ctx, err, u.deps.AuditLogPort)
	}
	token, err := u.newToken(request, in)
	if err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	signed, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, token.AccessToken())
	if err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	// A token that cannot be kept or recorded is not handed out.
	if err := u.deps.TemporaryTokenRepository.Create(ctx, token); err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	if err := u.deps.AuditLogPort.Record(ctx, temporaryTokenIssued(token)); err != nil {
		return IssueTemporaryTokenOutput{}, err
	}
	return IssueTemporaryTokenOutput{AccessToken: signed, Token: token}, nil
}

func (u *IssueTemporaryTokenUsecase) newToken(r systemUserTokenRequest, in IssueTemporaryTokenInput) (*domain.TemporaryToken, error) {
	details, err := domain.ParseAuthorizationDetails(r.audience, in.AuthorizationDetails)
	if err != nil {
		return nil, err
	}
	lifetime := u.deps.AccessTokenLifetime
	if in.ExpiresIn != 0 {
		if lifetime, err = domain.NewAccessTokenLifetime(in.ExpiresIn); err != nil {
			return nil, err
		}
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return nil, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return nil, err
	}
	return domain.NewTemporaryToken(id, r.app, r.subject, details, lifetime, u.deps.Now())
}

func temporaryTokenIssued(t *domain.TemporaryToken) audit.Event {
	event := systemUserTokenIssued(t.AccessToken())
	delete(event.Details, "scope")
	event.Details["authorization_details"] = t.AuthorizationDetails()
	event.Details["expires_at"] = t.AccessToken().ExpiresAt()
	return event
}
