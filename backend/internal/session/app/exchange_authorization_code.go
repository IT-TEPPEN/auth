package app

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ExchangeAuthorizationCodeUsecase: an app trades the authorization code for the person's ID token,
// access token and refresh token (POST /oauth2/token, ADR-010 §2).
type ExchangeAuthorizationCodeUsecase struct{ deps ExchangeAuthorizationCodeDeps }

type ExchangeAuthorizationCodeDeps struct {
	SSOClientPort                  SSOClientPort
	AuthorizationRequestRepository domain.AuthorizationRequestRepository
	RefreshTokenRepository         domain.RefreshTokenRepository
	IssuedAccessTokenRepository    domain.IssuedAccessTokenRepository
	SignInRepository               domain.SignInRepository
	SubjectReaderPort              SubjectReaderPort
	StandardAccessTokenCodecPort   StandardAccessTokenCodecPort
	IDTokenSignerPort              IDTokenSignerPort
	AuditLogPort                   AuditLogPort
	// SignInIdle is REFRESH_TOKEN_LIMIT: a sign-in ends when unused for this long (ADR-027 §2).
	SignInIdle          time.Duration
	AccessTokenLifetime domain.AccessTokenLifetime
	// ResourceAudience is the auth app's own API (ADR-026 §6): the access token is for userinfo and its
	// scopes.
	ResourceAudience domain.ResourceAudience
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// ExchangeAuthorizationCodeInput holds the parameters as the app sent them.
type ExchangeAuthorizationCodeInput struct {
	ClientID     string
	ClientSecret string // "" for a public app
	Code         string
	RedirectURI  string
	CodeVerifier string
}

type ExchangeAuthorizationCodeOutput struct {
	AccessToken  string
	Token        domain.StandardAccessToken
	IDToken      string
	RefreshToken string
}

func NewExchangeAuthorizationCodeUsecase(deps ExchangeAuthorizationCodeDeps) *ExchangeAuthorizationCodeUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ExchangeAuthorizationCodeUsecase{deps: deps}
}

// Run is ErrClientNotAuthenticated, ErrAuthorizationCodeInvalid or ErrAuthorizationCodeReused for a
// request it refuses. A reused code is recorded and stops the refresh token of its first trade; the
// sign-in stays (ADR-010 §2). The decisions are the domain's: the code's (AuthorizationRequest), the
// sign-in's (SignIn) and the tokens' (NewUserTokens).
func (u *ExchangeAuthorizationCodeUsecase) Run(ctx context.Context, in ExchangeAuthorizationCodeInput) (_ ExchangeAuthorizationCodeOutput, err error) {
	defer derrors.Wrap(&err, "session.ExchangeAuthorizationCodeUsecase.Run")
	client, err := domain.NewClientID(in.ClientID)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, ErrClientNotAuthenticated
	}
	authenticated, err := u.deps.SSOClientPort.Authenticate(ctx, client, in.ClientSecret)
	switch {
	case err != nil:
		return ExchangeAuthorizationCodeOutput{}, err
	case !authenticated:
		return ExchangeAuthorizationCodeOutput{}, ErrClientNotAuthenticated
	}
	request, grant, err := u.exchange(ctx, client, in)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	now := u.deps.Now()
	signIn, err := u.deps.SignInRepository.Find(ctx, grant.SignIn())
	switch {
	case err != nil:
		return ExchangeAuthorizationCodeOutput{}, err
	case signIn == nil || !signIn.Allows(grant, now, u.deps.SignInIdle):
		return ExchangeAuthorizationCodeOutput{}, ErrAuthorizationCodeInvalid
	}
	person, err := u.deps.SubjectReaderPort.Subject(ctx, grant.Account())
	switch {
	case err != nil:
		return ExchangeAuthorizationCodeOutput{}, err
	case person == nil:
		return ExchangeAuthorizationCodeOutput{}, ErrAuthorizationCodeInvalid
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	tokens, err := domain.NewUserTokens(grant, *person, domain.UserTokenSettings{
		Audience: u.deps.ResourceAudience, Lifetime: u.deps.AccessTokenLifetime,
	}, id, now)
	if errors.Is(err, domain.ErrAccountDeactivated) {
		return ExchangeAuthorizationCodeOutput{}, ErrAuthorizationCodeInvalid
	}
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	refreshToken, refreshTokenID, err := u.startRefreshToken(ctx, grant, request, now)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	// Asked with the refresh token stored: whoever takes the permission away after this finds the token
	// to stop it, and whoever did so before is seen here.
	allowed, err := u.deps.SSOClientPort.MaySignIn(ctx, client, grant.Account(), grant.Scopes(), grant.APIScopes())
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	if !allowed {
		if err := u.deps.RefreshTokenRepository.StopIssuedFor(ctx, request, now); err != nil {
			return ExchangeAuthorizationCodeOutput{}, err
		}
		return ExchangeAuthorizationCodeOutput{}, ErrAuthorizationCodeInvalid
	}
	issued, err := domain.NewIssuedAccessToken(tokens.Access(), refreshTokenID, grant)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	if err := u.deps.IssuedAccessTokenRepository.Create(ctx, issued); err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	accessToken, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, tokens.Access())
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	idToken, err := u.deps.IDTokenSignerPort.Sign(ctx, tokens.IDToken())
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	if err := u.deps.AuditLogPort.Record(ctx, userTokensIssued(tokens.Access(), grantAuthorizationCode)); err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	return ExchangeAuthorizationCodeOutput{
		AccessToken: accessToken, Token: tokens.Access(), IDToken: idToken, RefreshToken: refreshToken,
	}, nil
}

// exchange uses up the code and returns its request and what the person allowed. A reused code is
// recorded, and the refresh token of its first trade stops.
func (u *ExchangeAuthorizationCodeUsecase) exchange(ctx context.Context, client domain.ClientID, in ExchangeAuthorizationCodeInput) (domain.AuthorizationRequestID, domain.AuthorizationGrant, error) {
	code, errCode := domain.NewAuthorizationCodeHash(secret.Hash(in.Code))
	redirectURI, errURI := domain.NewRedirectURI(in.RedirectURI)
	var (
		verifier    domain.CodeVerifier
		errVerifier error
	)
	if in.CodeVerifier != "" {
		verifier, errVerifier = domain.NewCodeVerifier(in.CodeVerifier)
	}
	if in.Code == "" || errors.Join(errCode, errURI, errVerifier) != nil {
		return domain.AuthorizationRequestID{}, domain.AuthorizationGrant{}, ErrAuthorizationCodeInvalid
	}
	var (
		exchanged *domain.AuthorizationRequest
		grant     domain.AuthorizationGrant
	)
	err := u.deps.AuthorizationRequestRepository.UpdateByCode(ctx, code, func(_ context.Context, r *domain.AuthorizationRequest) error {
		exchanged = r
		var err error
		grant, err = r.Exchange(client, redirectURI, verifier, u.deps.Now())
		return err
	})
	if errors.Is(err, ErrAuthorizationCodeReused) {
		if err := u.deps.RefreshTokenRepository.StopIssuedFor(ctx, exchanged.ID(), u.deps.Now()); err != nil {
			return domain.AuthorizationRequestID{}, domain.AuthorizationGrant{}, err
		}
		if err := u.deps.AuditLogPort.Record(ctx, codeReused(exchanged, client)); err != nil {
			return domain.AuthorizationRequestID{}, domain.AuthorizationGrant{}, err
		}
	}
	if err != nil {
		return domain.AuthorizationRequestID{}, domain.AuthorizationGrant{}, err
	}
	return exchanged.ID(), grant, nil
}

// startRefreshToken stores the first refresh token of grant, and returns it with its ID.
func (u *ExchangeAuthorizationCodeUsecase) startRefreshToken(ctx context.Context, grant domain.AuthorizationGrant, request domain.AuthorizationRequestID, now time.Time) (string, domain.RefreshTokenID, error) {
	rawID, err := secret.RandomString(refreshTokenIDLength)
	if err != nil {
		return "", domain.RefreshTokenID{}, err
	}
	id, err := domain.NewRefreshTokenID(rawID)
	if err != nil {
		return "", domain.RefreshTokenID{}, err
	}
	token, err := secret.RandomString(refreshTokenLength)
	if err != nil {
		return "", domain.RefreshTokenID{}, err
	}
	hash, err := domain.NewRefreshTokenHash(secret.Hash(token))
	if err != nil {
		return "", domain.RefreshTokenID{}, err
	}
	refreshToken, err := domain.NewRefreshToken(id, grant, request, hash, now)
	if err != nil {
		return "", domain.RefreshTokenID{}, err
	}
	return token, id, u.deps.RefreshTokenRepository.Create(ctx, refreshToken)
}

// refreshTokenLength gives a refresh token of more than 256 bits; refreshTokenIDLength an ID of more
// than 128 bits.
const (
	refreshTokenLength   = 43
	refreshTokenIDLength = 22
)

// codeReused names the app that sent the code again, which may not be the one it was issued to.
func codeReused(r *domain.AuthorizationRequest, sentBy domain.ClientID) audit.Event {
	return audit.Event{
		Actor: audit.AnonymousActor, Action: actionIssueUserTokens,
		Target: &audit.Target{Type: "users", ID: strconv.FormatInt(r.Account().Int64(), 10)}, Result: audit.Failure, Reason: reasonCodeReused,
		Details: map[string]any{"client_id": sentBy.String(), "issued_to": r.Client().String()},
	}
}

const reasonCodeReused = "code_reused"
