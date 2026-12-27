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
// request it refuses. A reused code is recorded; the sign-in stays (ADR-010 §2).
func (u *ExchangeAuthorizationCodeUsecase) Run(ctx context.Context, in ExchangeAuthorizationCodeInput) (_ ExchangeAuthorizationCodeOutput, err error) {
	defer derrors.Wrap(&err, "session.ExchangeAuthorizationCodeUsecase.Run")
	client, err := u.authenticate(ctx, in.ClientID, in.ClientSecret)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	request, err := u.exchange(ctx, client, in)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	signIn, person, err := u.signedIn(ctx, request)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	return u.issue(ctx, request, signIn, person)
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

// exchange marks the code used and returns its request.
func (u *ExchangeAuthorizationCodeUsecase) exchange(ctx context.Context, client domain.ClientID, in ExchangeAuthorizationCodeInput) (*domain.AuthorizationRequest, error) {
	code, errCode := domain.NewAuthorizationCodeHash(secret.Hash(in.Code))
	redirectURI, errURI := domain.NewRedirectURI(in.RedirectURI)
	verifier, errVerifier := domain.NewCodeVerifier(in.CodeVerifier)
	if in.Code == "" || errors.Join(errCode, errURI, errVerifier) != nil {
		return nil, ErrAuthorizationCodeInvalid
	}
	var exchanged *domain.AuthorizationRequest
	err := u.deps.AuthorizationRequestRepository.UpdateByCode(ctx, code, func(r *domain.AuthorizationRequest) error {
		exchanged = r
		return r.Exchange(client, redirectURI, verifier, u.deps.Now())
	})
	if errors.Is(err, ErrAuthorizationCodeReused) {
		if err := u.deps.AuditLogPort.Record(ctx, codeReused(exchanged, client)); err != nil {
			return nil, err
		}
	}
	if err != nil {
		return nil, err
	}
	return exchanged, nil
}

// signedIn reads the code's sign-in, which must not have ended since, and the person.
func (u *ExchangeAuthorizationCodeUsecase) signedIn(ctx context.Context, r *domain.AuthorizationRequest) (*domain.SignIn, *domain.Subject, error) {
	signIn, err := u.deps.SignInRepository.Find(ctx, r.SignIn())
	switch {
	case err != nil:
		return nil, nil, err
	case signIn == nil || !signIn.IsValid(u.deps.Now(), u.deps.SignInIdle):
		return nil, nil, ErrAuthorizationCodeInvalid
	}
	person, err := u.deps.SubjectReaderPort.Subject(ctx, r.Account())
	switch {
	case err != nil:
		return nil, nil, err
	case person == nil || person.Deactivated:
		return nil, nil, ErrAuthorizationCodeInvalid
	}
	return signIn, person, nil
}

func (u *ExchangeAuthorizationCodeUsecase) issue(ctx context.Context, r *domain.AuthorizationRequest, signIn *domain.SignIn, person *domain.Subject) (ExchangeAuthorizationCodeOutput, error) {
	now := u.deps.Now()
	subject, err := domain.UserSubject(r.Account())
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	token, err := domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject: subject, Client: r.Client(), Audience: u.deps.ResourceAudience, Scopes: r.Scopes(),
		ID: id, IssuedAt: now, Lifetime: u.deps.AccessTokenLifetime,
	})
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	idToken, err := domain.NewIDToken(domain.IDTokenValues{
		Person: *person, Client: r.Client(), Scopes: r.Scopes(), Nonce: r.Nonce(), AuthTime: r.AuthTime(),
		Method: signIn.Method(), IssuedAt: now, Lifetime: u.deps.AccessTokenLifetime,
	})
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	signedAccess, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, token)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	signedID, err := u.deps.IDTokenSignerPort.Sign(ctx, idToken)
	if err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	// Tokens that cannot be recorded are not handed out.
	if err := u.deps.AuditLogPort.Record(ctx, userTokensIssued(token)); err != nil {
		return ExchangeAuthorizationCodeOutput{}, err
	}
	return ExchangeAuthorizationCodeOutput{AccessToken: signedAccess, Token: token, IDToken: signedID}, nil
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
