package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IssueSystemUserTokenUsecase: an approved app gets a standard-format access token as one of its
// system users, for one API, with an assertion it signs (POST /oauth2/token, ADR-026 §8).
type IssueSystemUserTokenUsecase struct{ deps IssueSystemUserTokenDeps }

type IssueSystemUserTokenDeps struct {
	TokenAssertionPort           port.TokenAssertionPort
	SystemUserPort               port.SystemUserPort
	APIPort                      port.APIPort
	StandardAccessTokenCodecPort port.StandardAccessTokenCodecPort
	AuditLogPort                 port.AuditLogPort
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
	request := newSystemUserTokenRequest(assertion, in)
	scopes, err := u.scopesFor(ctx, request)
	if refused := refusedPart(err); refused != "" {
		if err := u.deps.AuditLogPort.Record(ctx, request.denied(refused)); err != nil {
			return IssueSystemUserTokenOutput{}, err
		}
	}
	if err != nil {
		return IssueSystemUserTokenOutput{}, err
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

// systemUserTokenRequest is what an app asks for. A part that is malformed is zero.
type systemUserTokenRequest struct {
	app      domain.ClientID
	subject  domain.TokenSubject
	audience domain.ResourceAudience
	scopes   domain.ScopeSet
	// everyScope: the app named no scope. badScope: what it named is malformed.
	everyScope, badScope bool
}

func newSystemUserTokenRequest(assertion port.TokenAssertion, in IssueSystemUserTokenInput) systemUserTokenRequest {
	r := systemUserTokenRequest{app: assertion.App, everyScope: in.Scope == ""}
	r.subject, _ = domain.SystemUserSubject(assertion.Subject)
	r.audience, _ = domain.NewResourceAudience(in.Resource)
	scopes, err := domain.ParseScopeSet(in.Scope)
	r.scopes, r.badScope = scopes, err != nil
	return r
}

// refusedPart names, for the audit log, the part of the request that err refuses; "" if err is no refusal.
func refusedPart(err error) string {
	switch {
	case errors.Is(err, ErrSystemUserNotUsable):
		return "sub"
	case errors.Is(err, ErrUnknownResource):
		return "resource"
	case errors.Is(err, ErrScopeNotAssigned):
		return "scope"
	}
	return ""
}

func (u *IssueSystemUserTokenUsecase) scopesFor(ctx context.Context, r systemUserTokenRequest) (domain.ScopeSet, error) {
	if r.subject.IsZero() {
		return domain.ScopeSet{}, ErrSystemUserNotUsable
	}
	systemUser, err := u.deps.SystemUserPort.Find(ctx, r.subject.String())
	switch {
	case err != nil:
		return domain.ScopeSet{}, err
	case systemUser == nil || systemUser.App != r.app.String() || !systemUser.Active:
		return domain.ScopeSet{}, ErrSystemUserNotUsable
	case r.audience.IsZero():
		return domain.ScopeSet{}, ErrUnknownResource
	}
	api, err := u.deps.APIPort.IDOf(ctx, r.audience.String())
	switch {
	case err != nil:
		return domain.ScopeSet{}, err
	case api == "":
		return domain.ScopeSet{}, ErrUnknownResource
	}
	usable, err := scopeSet(systemUser.Scopes[api])
	switch {
	case err != nil:
		return domain.ScopeSet{}, err
	case usable.IsEmpty() || r.badScope:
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

func scopeSet(names []string) (domain.ScopeSet, error) {
	scopes := make([]domain.Scope, len(names))
	var errs []error
	for i, name := range names {
		var err error
		scopes[i], err = domain.NewScope(name)
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil {
		return domain.ScopeSet{}, err
	}
	return domain.NewScopeSet(scopes...)
}

func systemUserTokenIssued(token domain.StandardAccessToken) audit.Event {
	id := token.Subject().String()
	return audit.Event{
		Actor: audit.Actor{Type: audit.SystemUser, ID: id}, Action: actionIssueSystemUserToken,
		Target: &audit.Target{Type: "system_users", ID: id}, Result: audit.Success,
		Details: map[string]any{
			"jti": token.JWTID().String(), "client_id": token.Client().String(), "sub": id,
			"aud": token.Audience().String(), "scope": token.Scopes().String(),
		},
	}
}

// denied has no system user as its actor: the app only named one, which may not be its own.
func (r systemUserTokenRequest) denied(refused string) audit.Event {
	var target *audit.Target
	if !r.subject.IsZero() {
		target = &audit.Target{Type: "system_users", ID: r.subject.String()}
	}
	return audit.Event{
		Actor: audit.AnonymousActor, Action: actionIssueSystemUserToken, Target: target,
		Result: audit.Denied, Reason: audit.ReasonNotAllowed,
		Details: map[string]any{
			"client_id": r.app.String(), "sub": r.subject.String(), "aud": r.audience.String(), "scope": r.scopes.String(), "refused": refused,
		},
	}
}
