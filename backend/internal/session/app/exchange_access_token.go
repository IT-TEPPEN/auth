package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ExchangeAccessTokenUsecase: an app trades the access token it got for a person for one of another
// app's API, to call it as that person (POST /oauth2/token, RFC 8693, ADR-010 §2.1). The app called
// may go on with ExchangeReceivedTokenUsecase.
type ExchangeAccessTokenUsecase struct{ deps ExchangeAccessTokenDeps }

type ExchangeAccessTokenDeps struct {
	SSOClientPort                SSOClientPort
	APIPort                      APIPort
	IssuedAccessTokenRepository  domain.IssuedAccessTokenRepository
	RefreshTokenRepository       domain.RefreshTokenRepository
	SignInRepository             domain.SignInRepository
	SubjectReaderPort            SubjectReaderPort
	StandardAccessTokenCodecPort StandardAccessTokenCodecPort
	AuditLogPort                 AuditLogPort
	// SignInIdle is REFRESH_TOKEN_LIMIT: a sign-in ends when unused for this long (ADR-027 §2).
	SignInIdle          time.Duration
	AccessTokenLifetime domain.AccessTokenLifetime
	// ResourceAudience is the auth app's own API, which the tokens traded are for.
	ResourceAudience domain.ResourceAudience
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// ExchangeAccessTokenInput holds the parameters as the app sent them.
type ExchangeAccessTokenInput struct {
	ClientID     string
	ClientSecret string // "" for a public app
	SubjectToken string
	Resource     string // the API's identifier
	Scope        string // space-separated; "" for every scope the app has at the API
}

type ExchangeAccessTokenOutput struct {
	AccessToken string
	Token       domain.StandardAccessToken
}

func NewExchangeAccessTokenUsecase(deps ExchangeAccessTokenDeps) *ExchangeAccessTokenUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ExchangeAccessTokenUsecase{deps: deps}
}

// Run is ErrClientNotAuthenticated, ErrPublicClient, ErrSubjectTokenInvalid, ErrUnknownResource,
// ErrAPINotGranted or ErrScopeNotGranted for a request it refuses. No request changes the sign-in or
// any other token, so an app may trade the same token several times, at once too.
func (u *ExchangeAccessTokenUsecase) Run(ctx context.Context, in ExchangeAccessTokenInput) (_ ExchangeAccessTokenOutput, err error) {
	defer derrors.Wrap(&err, "session.ExchangeAccessTokenUsecase.Run")
	client, err := domain.NewClientID(in.ClientID)
	if err != nil {
		return ExchangeAccessTokenOutput{}, ErrClientNotAuthenticated
	}
	authenticated, err := u.deps.SSOClientPort.Authenticate(ctx, client, in.ClientSecret)
	switch {
	case err != nil:
		return ExchangeAccessTokenOutput{}, err
	case !authenticated:
		return ExchangeAccessTokenOutput{}, ErrClientNotAuthenticated
	case in.ClientSecret == "":
		return ExchangeAccessTokenOutput{}, ErrPublicClient
	}
	now := u.deps.Now()
	subject, issued, err := u.subjectToken(ctx, client, in.SubjectToken)
	if err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	if err := u.checkStillAllowed(ctx, issued, now); err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	audience, scopes, err := u.scopesAt(ctx, client, issued, in)
	switch {
	case errors.Is(err, ErrUnknownResource), errors.Is(err, ErrAPINotGranted):
		return ExchangeAccessTokenOutput{}, u.deny(ctx, accessTokenExchangeDenied(client, subject, in, refusedResource), err)
	case errors.Is(err, ErrScopeNotGranted):
		return ExchangeAccessTokenOutput{}, u.deny(ctx, accessTokenExchangeDenied(client, subject, in, refusedScope), err)
	case err != nil:
		return ExchangeAccessTokenOutput{}, err
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	token, err := domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject: subject.Subject(), Client: client, Audience: audience, Scopes: scopes,
		ID: id, IssuedAt: now, Lifetime: u.deps.AccessTokenLifetime,
	})
	if err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	traded, err := issued.Traded(token)
	if err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	if err := u.deps.IssuedAccessTokenRepository.Create(ctx, traded); err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	signed, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, token)
	if err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	// A token that cannot be recorded is not handed out.
	if err := u.deps.AuditLogPort.Record(ctx, accessTokenExchanged(token, subject)); err != nil {
		return ExchangeAccessTokenOutput{}, err
	}
	return ExchangeAccessTokenOutput{AccessToken: signed, Token: token}, nil
}

// deny is reason, once event is recorded.
func (u *ExchangeAccessTokenUsecase) deny(ctx context.Context, event audit.Event, reason error) error {
	if err := u.deps.AuditLogPort.Record(ctx, event); err != nil {
		return err
	}
	return reason
}

// subjectToken checks the token the app sent, which must have been issued to it for a person. One
// issued to another app, or for another API, is recorded: it may have been stolen.
func (u *ExchangeAccessTokenUsecase) subjectToken(ctx context.Context, client domain.ClientID, raw string) (domain.StandardAccessToken, *domain.IssuedAccessToken, error) {
	token, err := u.deps.StandardAccessTokenCodecPort.Verify(ctx, raw, u.deps.ResourceAudience)
	var other *domain.WrongAudienceError
	switch {
	case errors.As(err, &other):
		return domain.StandardAccessToken{}, nil, u.deny(ctx, tokenOfAnotherAPI(other.Token, client), fmt.Errorf("%w: %w", ErrSubjectTokenInvalid, err))
	case errors.Is(err, domain.ErrTokenExpired), errors.Is(err, domain.ErrTokenMissing), errors.Is(err, domain.ErrNotStandardToken),
		errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrTokenAudience):
		return domain.StandardAccessToken{}, nil, fmt.Errorf("%w: %w", ErrSubjectTokenInvalid, err)
	case err != nil:
		return domain.StandardAccessToken{}, nil, err
	}
	if token.Client() != client {
		return domain.StandardAccessToken{}, nil, u.deny(ctx, tokenOfAnotherApp(token, client), ErrSubjectTokenInvalid)
	}
	issued, err := u.deps.IssuedAccessTokenRepository.Find(ctx, token.JWTID())
	switch {
	case err != nil:
		return domain.StandardAccessToken{}, nil, err
	case issued == nil: // a system user's, or issued before these were kept
		return domain.StandardAccessToken{}, nil, ErrSubjectTokenInvalid
	}
	return token, issued, nil
}

// checkStillAllowed is ErrSubjectTokenInvalid unless the app could still refresh: the refresh token
// issued came with is not stopped, the sign-in goes on, the app may sign the person in, and the
// account is active.
func (u *ExchangeAccessTokenUsecase) checkStillAllowed(ctx context.Context, issued *domain.IssuedAccessToken, now time.Time) error {
	refreshToken, err := u.deps.RefreshTokenRepository.Find(ctx, issued.RefreshToken())
	switch {
	case err != nil:
		return err
	case refreshToken == nil:
		return ErrSubjectTokenInvalid
	}
	grant := refreshToken.Grant()
	signIn, err := u.deps.SignInRepository.Find(ctx, grant.SignIn())
	switch {
	case err != nil:
		return err
	case signIn == nil || !refreshToken.IsUsable(signIn, now, u.deps.SignInIdle):
		return ErrSubjectTokenInvalid
	}
	allowed, err := u.deps.SSOClientPort.MaySignIn(ctx, grant.Client(), grant.Account(), grant.Scopes(), grant.APIScopes())
	switch {
	case err != nil:
		return err
	case !allowed:
		return ErrSubjectTokenInvalid
	}
	person, err := u.deps.SubjectReaderPort.Subject(ctx, grant.Account())
	switch {
	case err != nil:
		return err
	case person == nil || person.Deactivated:
		return ErrSubjectTokenInvalid
	}
	return nil
}

// scopesAt decides what the new token is for: the API the app named, and its scopes there now.
func (u *ExchangeAccessTokenUsecase) scopesAt(ctx context.Context, client domain.ClientID, issued *domain.IssuedAccessToken, in ExchangeAccessTokenInput) (domain.ResourceAudience, domain.ScopeSet, error) {
	audience, err := domain.NewResourceAudience(in.Resource)
	if err != nil {
		return domain.ResourceAudience{}, domain.ScopeSet{}, ErrUnknownResource
	}
	rawAPI, err := u.deps.APIPort.IDOf(ctx, audience.String())
	switch {
	case err != nil:
		return domain.ResourceAudience{}, domain.ScopeSet{}, err
	case rawAPI == "":
		return domain.ResourceAudience{}, domain.ScopeSet{}, ErrUnknownResource
	}
	api, err := domain.NewAPIID(rawAPI)
	if err != nil {
		return domain.ResourceAudience{}, domain.ScopeSet{}, err
	}
	asked, err := domain.ParseScopeSet(in.Scope)
	if err != nil {
		return domain.ResourceAudience{}, domain.ScopeSet{}, ErrScopeNotGranted
	}
	settings, err := u.deps.SSOClientPort.Find(ctx, client)
	switch {
	case err != nil:
		return domain.ResourceAudience{}, domain.ScopeSet{}, err
	case settings == nil || settings.Stopped:
		return domain.ResourceAudience{}, domain.ScopeSet{}, ErrClientNotAuthenticated
	}
	scopes, err := issued.ScopesFor(api, asked, settings.DelegatedAPIScopes)
	return audience, scopes, err
}

// accessTokenExchanged also names the token traded, whose own record tells how the app got it.
func accessTokenExchanged(token, traded domain.StandardAccessToken) audit.Event {
	event := userTokensIssued(token, grantTokenExchange)
	event.Details["subject_jti"] = traded.JWTID().String()
	return event
}

// accessTokenExchangeDenied: a part of in that is malformed is left empty.
func accessTokenExchangeDenied(client domain.ClientID, subject domain.StandardAccessToken, in ExchangeAccessTokenInput, refused string) audit.Event {
	audience, _ := domain.NewResourceAudience(in.Resource)
	scopes, _ := domain.ParseScopeSet(in.Scope)
	return userTokensDenied(subject, client, audience, scopes, refused)
}
