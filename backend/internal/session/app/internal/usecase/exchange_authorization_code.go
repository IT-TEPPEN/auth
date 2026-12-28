package usecase

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ExchangeAuthorizationCodeUsecase: an app trades the authorization code for the person's ID token and
// access token (POST /oauth2/token, ADR-010 §2).
type ExchangeAuthorizationCodeUsecase struct{ deps ExchangeAuthorizationCodeDeps }

type ExchangeAuthorizationCodeDeps struct {
	SSOClientPort                  port.SSOClientPort
	AuthorizationRequestRepository domain.AuthorizationRequestRepository
	SignInRepository               domain.SignInRepository
	SubjectReaderPort              port.SubjectReaderPort
	StandardAccessTokenCodecPort   port.StandardAccessTokenCodecPort
	IDTokenSignerPort              port.IDTokenSignerPort
	AuditLogPort                   port.AuditLogPort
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
	AccessToken string
	Token       domain.StandardAccessToken
	IDToken     string
}

func NewExchangeAuthorizationCodeUsecase(deps ExchangeAuthorizationCodeDeps) *ExchangeAuthorizationCodeUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ExchangeAuthorizationCodeUsecase{deps: deps}
}

// Run is ErrClientNotAuthenticated, ErrAuthorizationCodeInvalid or ErrAuthorizationCodeReused for a
// request it refuses. A reused code is recorded; the sign-in stays (ADR-010 §2). The decisions are the
// domain's: the code's (AuthorizationRequest), the sign-in's (SignIn) and the tokens' (NewUserTokens).
func (u *ExchangeAuthorizationCodeUsecase) Run(ctx context.Context, in ExchangeAuthorizationCodeInput) (_ ExchangeAuthorizationCodeOutput, err error) {
	defer derrors.Wrap(&err, "session.ExchangeAuthorizationCodeUsecase.Run")
	client, err := u.authenticate(ctx, in.ClientID, in.ClientSecret)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	grant, err := u.exchange(ctx, client, in)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	signIn, err := u.deps.SignInRepository.Find(ctx, grant.SignIn())
	switch {
	case err != nil:
		return ExchangeAuthorizationCodeOutput{}, err
	case signIn == nil || !signIn.Allows(grant, u.deps.Now(), u.deps.SignInIdle):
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
	}, id, u.deps.Now())
	if errors.Is(err, domain.ErrAccountDeactivated) {
		return ExchangeAuthorizationCodeOutput{}, ErrAuthorizationCodeInvalid
	}
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	return u.sign(ctx, tokens)
}

func (u *ExchangeAuthorizationCodeUsecase) authenticate(ctx context.Context, rawID, clientSecret string) (domain.ClientID, error) {
	id, err := domain.NewClientID(rawID)
	if err != nil {
		return domain.ClientID{}, ErrClientNotAuthenticated
	}
	ok, err := u.deps.SSOClientPort.Authenticate(ctx, id, clientSecret)
	switch {
	case err != nil:
		return domain.ClientID{}, err
	case !ok:
		return domain.ClientID{}, ErrClientNotAuthenticated
	}
	return id, nil
}

// exchange uses up the code and returns what the person allowed. A reused code is recorded.
func (u *ExchangeAuthorizationCodeUsecase) exchange(ctx context.Context, client domain.ClientID, in ExchangeAuthorizationCodeInput) (domain.AuthorizationGrant, error) {
	code, errCode := domain.NewAuthorizationCodeHash(secret.Hash(in.Code))
	redirectURI, errURI := domain.NewRedirectURI(in.RedirectURI)
	verifier, errVerifier := domain.NewCodeVerifier(in.CodeVerifier)
	if in.Code == "" || errors.Join(errCode, errURI, errVerifier) != nil {
		return domain.AuthorizationGrant{}, ErrAuthorizationCodeInvalid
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
		if err := u.deps.AuditLogPort.Record(ctx, codeReused(exchanged, client)); err != nil {
			return domain.AuthorizationGrant{}, err
		}
	}
	return grant, err
}

// sign signs the tokens and records them; tokens that cannot be recorded are not handed out.
func (u *ExchangeAuthorizationCodeUsecase) sign(ctx context.Context, tokens domain.UserTokens) (ExchangeAuthorizationCodeOutput, error) {
	access, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, tokens.Access())
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	idToken, err := u.deps.IDTokenSignerPort.Sign(ctx, tokens.IDToken())
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	if err := u.deps.AuditLogPort.Record(ctx, userTokensIssued(tokens.Access())); err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	return ExchangeAuthorizationCodeOutput{AccessToken: access, Token: tokens.Access(), IDToken: idToken}, nil
}

func userTokensIssued(token domain.StandardAccessToken) audit.Event {
	account, _ := token.Subject().AccountID()
	return audit.Event{
		Actor: audit.UserActor(account.Int64()), Action: actionIssueUserTokens,
		Target: &audit.Target{Type: "users", ID: token.Subject().String()}, Result: audit.Success,
		Details: map[string]any{
			"jti": token.JWTID().String(), "client_id": token.Client().String(),
			"aud": token.Audience().String(), "scope": token.Scopes().String(),
		},
	}
}

// codeReused names the app that sent the code again, which may not be the one it was issued to.
func codeReused(r *domain.AuthorizationRequest, sentBy domain.ClientID) audit.Event {
	return audit.Event{
		Actor: audit.AnonymousActor, Action: actionIssueUserTokens,
		Target: &audit.Target{Type: "users", ID: strconv.FormatInt(r.Account().Int64(), 10)}, Result: audit.Failure, Reason: reasonCodeReused,
		Details: map[string]any{"client_id": sentBy.String(), "issued_to": r.Client().String()},
	}
}

const reasonCodeReused = "code_reused"
