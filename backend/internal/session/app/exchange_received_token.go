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
	received, issued, err := u.receivedToken(ctx, client, app.API, in.SubjectToken)
	if err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	request := newReceivedTokenExchange(client, received, in)
	if err := u.checkAppsBefore(ctx, request); err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	if err := u.checkSignIn(ctx, issued, now); err != nil {
		return ExchangeReceivedTokenOutput{}, err
	}
	audience, scopes, err := u.scopesAt(ctx, app, in)
	switch {
	case errors.Is(err, ErrUnknownResource), errors.Is(err, ErrAPINotGranted):
		return ExchangeReceivedTokenOutput{}, u.deny(ctx, request.denied(refusedResource), err)
	case errors.Is(err, ErrScopeNotGranted):
		return ExchangeReceivedTokenOutput{}, u.deny(ctx, request.denied(refusedScope), err)
	case err != nil:
		return ExchangeReceivedTokenOutput{}, err
	}
	actors, err := received.ActorsAt(client)
	switch {
	case errors.Is(err, ErrTooManyActors):
		return ExchangeReceivedTokenOutput{}, u.deny(ctx, request.denied(refusedActors), err)
	case err != nil:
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

// deny is reason, once event is recorded.
func (u *ExchangeReceivedTokenUsecase) deny(ctx context.Context, event audit.Event, reason error) error {
	if err := u.deps.AuditLogPort.Record(ctx, event); err != nil {
		return err
	}
	return reason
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

// receivedToken checks that the token was for api, client's own, and for a person. One for another API
// is recorded: it may have been stolen.
func (u *ExchangeReceivedTokenUsecase) receivedToken(ctx context.Context, client domain.ClientID, api domain.ResourceAudience, raw string) (domain.StandardAccessToken, *domain.IssuedAccessToken, error) {
	token, err := u.deps.StandardAccessTokenCodecPort.Verify(ctx, raw, api)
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
func (u *ExchangeReceivedTokenUsecase) checkAppsBefore(ctx context.Context, request receivedTokenExchange) error {
	clients := request.received.Actors().Clients()
	for _, client := range clients[:max(len(clients)-1, 0)] {
		app, err := u.deps.ApprovedAppPort.Find(ctx, client)
		switch {
		case err != nil:
			return err
		case app == nil:
			return u.deny(ctx, request.deniedFor(client), ErrSubjectTokenInvalid)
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
	event.Details["actors"] = clientIDs(token.Actors().Clients())
	return event
}

// receivedTokenExchange is what an app asks for with a token it was called with. A part that is
// malformed is zero.
type receivedTokenExchange struct {
	client   domain.ClientID
	received domain.StandardAccessToken
	audience domain.ResourceAudience
	scopes   domain.ScopeSet
}

func newReceivedTokenExchange(client domain.ClientID, received domain.StandardAccessToken, in ExchangeReceivedTokenInput) receivedTokenExchange {
	r := receivedTokenExchange{client: client, received: received}
	r.audience, _ = domain.NewResourceAudience(in.Resource)
	r.scopes, _ = domain.ParseScopeSet(in.Scope)
	return r
}

func (r receivedTokenExchange) denied(refused string) audit.Event {
	event := userTokensDenied(r.received, r.client, r.audience, r.scopes, refused)
	before := r.received.Actors().Clients()
	if len(before) == 0 {
		before = []domain.ClientID{r.received.Client()}
	}
	event.Details["actors"] = append([]string{r.client.String()}, clientIDs(before)...)
	return event
}

// deniedFor names the app the request came through that is not approved now, or was stopped.
func (r receivedTokenExchange) deniedFor(notApproved domain.ClientID) audit.Event {
	event := r.denied(refusedApproval)
	event.Details["not_approved"] = notApproved.String()
	return event
}

func clientIDs(clients []domain.ClientID) []string {
	ids := make([]string, len(clients))
	for i, client := range clients {
		ids[i] = client.String()
	}
	return ids
}
