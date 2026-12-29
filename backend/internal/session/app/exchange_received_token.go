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

// ExchangeReceivedTokenUsecase: an app that was called for a person trades the access token it was
// called with for one of another app's API, to call that as the person too (POST /oauth2/token, RFC
// 8693, ADR-010 §2.1). The person did not choose the app, and may not know it: an administrator must
// have approved it.
type ExchangeReceivedTokenUsecase struct{ deps ExchangeReceivedTokenDeps }

type ExchangeReceivedTokenDeps struct {
	TokenAssertionPort           TokenAssertionPort
	ApprovedAppPort              ApprovedAppPort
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
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// ExchangeReceivedTokenInput holds the parameters as the app sent them.
type ExchangeReceivedTokenInput struct {
	ClientID        string // may be "": the assertion names the app
	ClientAssertion string
	SubjectToken    string
	Resource        string // the API's identifier
	Scope           string // space-separated; "" for every scope the app has at the API
}

type ExchangeReceivedTokenOutput struct {
	AccessToken string
	Token       domain.StandardAccessToken
}

func NewExchangeReceivedTokenUsecase(deps ExchangeReceivedTokenDeps) *ExchangeReceivedTokenUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ExchangeReceivedTokenUsecase{deps: deps}
}

// Run is ErrClientNotAuthenticated, ErrSubjectTokenInvalid, ErrTooManyActors, ErrUnknownResource,
// ErrAPINotGranted or ErrScopeNotGranted for a request it refuses. The new token ends no later than the
// one traded.
func (u *ExchangeReceivedTokenUsecase) Run(ctx context.Context, in ExchangeReceivedTokenInput) (_ ExchangeReceivedTokenOutput, err error) {
	defer derrors.Wrap(&err, "session.ExchangeReceivedTokenUsecase.Run")
	client, app, err := u.authenticate(ctx, in.ClientID, in.ClientAssertion)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	now := u.deps.Now()
	received, issued, err := u.receivedToken(ctx, app.API, in.SubjectToken)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	if err := u.checkAppsBefore(ctx, received); err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	if err := u.checkSignIn(ctx, issued, now); err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	audience, scopes, err := u.scopesAt(ctx, app, in)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	actors, err := received.ActorsAt(client)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	lifetime, err := u.deps.AccessTokenLifetime.Until(received.ExpiresAt(), now)
	if err != nil { // it ends within the second
		return ExchangeReceivedTokenOutput{}, ErrSubjectTokenInvalid
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	token, err := domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject: received.Subject(), Client: client, Actors: actors, Audience: audience, Scopes: scopes,
		ID: id, IssuedAt: now, Lifetime: lifetime,
	})
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	traded, err := issued.Traded(token)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	if err := u.deps.IssuedAccessTokenRepository.Create(ctx, traded); err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	signed, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, token)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	// A token that cannot be recorded is not handed out.
	if err := u.deps.AuditLogPort.Record(ctx, receivedTokenExchanged(token, received)); err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	return ExchangeReceivedTokenOutput{AccessToken: signed, Token: token}, nil
}

// authenticate returns the app that signed assertion about itself (private_key_jwt, OIDC Core §9). An
// assertion about one of its system users asks for another kind of token.
func (u *ExchangeReceivedTokenUsecase) authenticate(ctx context.Context, clientID, assertion string) (domain.ClientID, *ApprovedApp, error) {
	signed, err := u.deps.TokenAssertionPort.Check(ctx, assertion)
	switch {
	case errors.Is(err, ErrInvalidAssertion):
		return domain.ClientID{}, nil, fmt.Errorf("%w: %w", ErrClientNotAuthenticated, err)
	case err != nil:
		return domain.ClientID{}, nil, err
	case signed.Subject != signed.App.String(), clientID != "" && clientID != signed.App.String():
		return domain.ClientID{}, nil, ErrClientNotAuthenticated
	}
	app, err := u.deps.ApprovedAppPort.Find(ctx, signed.App)
	switch {
	case err != nil:
		return domain.ClientID{}, nil, err
	case app == nil:
		return domain.ClientID{}, nil, ErrClientNotAuthenticated
	}
	return signed.App, app, nil
}

// receivedToken checks that the token was for api, the app's own, and for a person.
func (u *ExchangeReceivedTokenUsecase) receivedToken(ctx context.Context, api domain.ResourceAudience, raw string) (domain.StandardAccessToken, *domain.IssuedAccessToken, error) {
	token, err := u.deps.StandardAccessTokenCodecPort.Verify(ctx, raw, api)
	switch {
	case errors.Is(err, domain.ErrTokenExpired), errors.Is(err, domain.ErrTokenMissing), errors.Is(err, domain.ErrNotStandardToken),
		errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrTokenAudience):
		return domain.StandardAccessToken{}, nil, fmt.Errorf("%w: %w", ErrSubjectTokenInvalid, err)
	case err != nil:
		return domain.StandardAccessToken{}, nil, err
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

// checkAppsBefore is ErrSubjectTokenInvalid if an app the request came through is no longer approved,
// or was stopped. The first, which the person signed in to, needs no approval: see checkSignIn.
func (u *ExchangeReceivedTokenUsecase) checkAppsBefore(ctx context.Context, received domain.StandardAccessToken) error {
	clients := received.Actors().Clients()
	for _, client := range clients[:max(len(clients)-1, 0)] {
		app, err := u.deps.ApprovedAppPort.Find(ctx, client)
		switch {
		case err != nil:
			return err
		case app == nil:
			return ErrSubjectTokenInvalid
		}
	}
	return nil
}

// checkSignIn is ErrSubjectTokenInvalid unless the app the person signed in to could still refresh: its
// refresh token is not stopped, the sign-in goes on, it may sign the person in, and the account is
// active.
func (u *ExchangeReceivedTokenUsecase) checkSignIn(ctx context.Context, issued *domain.IssuedAccessToken, now time.Time) error {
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

// scopesAt decides what the new token is for: the API the app named, and the scopes its owners granted
// the app there. The auth app's own API is not among them.
func (u *ExchangeReceivedTokenUsecase) scopesAt(ctx context.Context, app *ApprovedApp, in ExchangeReceivedTokenInput) (domain.ResourceAudience, domain.ScopeSet, error) {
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
	granted := app.DelegatedAPIScopes.Of(api)
	switch {
	case err != nil:
		return domain.ResourceAudience{}, domain.ScopeSet{}, ErrScopeNotGranted
	case granted.IsEmpty():
		return domain.ResourceAudience{}, domain.ScopeSet{}, ErrAPINotGranted
	case asked.IsEmpty():
		return audience, granted, nil
	case granted.Intersect(asked) != asked:
		return domain.ResourceAudience{}, domain.ScopeSet{}, ErrScopeNotGranted
	}
	return audience, asked, nil
}

// receivedTokenExchanged also names the token traded, and the apps the request came through.
func receivedTokenExchanged(token, received domain.StandardAccessToken) audit.Event {
	event := userTokensIssued(token, grantTokenExchange)
	event.Details["subject_jti"] = received.JWTID().String()
	var actors []string
	for _, client := range token.Actors().Clients() {
		actors = append(actors, client.String())
	}
	event.Details["actors"] = actors
	return event
}
