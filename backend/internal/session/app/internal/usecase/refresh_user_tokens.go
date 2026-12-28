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

// RefreshUserTokensUsecase: an app trades the person's refresh token for new tokens, and a new
// refresh token in its place (POST /oauth2/token, ADR-027 §7).
type RefreshUserTokensUsecase struct{ deps RefreshUserTokensDeps }

type RefreshUserTokensDeps struct {
	SSOClientPort                port.SSOClientPort
	RefreshTokenRepository       domain.RefreshTokenRepository
	SignInRepository             domain.SignInRepository
	SubjectReaderPort            port.SubjectReaderPort
	StandardAccessTokenCodecPort port.StandardAccessTokenCodecPort
	IDTokenSignerPort            port.IDTokenSignerPort
	AuditLogPort                 port.AuditLogPort
	// SignInIdle is REFRESH_TOKEN_LIMIT: a sign-in ends when unused for this long (ADR-027 §2).
	SignInIdle          time.Duration
	AccessTokenLifetime domain.AccessTokenLifetime
	// ResourceAudience is the auth app's own API (ADR-026 §6).
	ResourceAudience domain.ResourceAudience
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// RefreshUserTokensInput holds the parameters as the app sent them.
type RefreshUserTokensInput struct {
	ClientID     string
	ClientSecret string // "" for a public app
	RefreshToken string
	// Scope may narrow the scopes of the new tokens; "" keeps them (RFC 6749 §6).
	Scope string
}

type RefreshUserTokensOutput struct {
	AccessToken  string
	Token        domain.StandardAccessToken
	IDToken      string
	RefreshToken string
}

func NewRefreshUserTokensUsecase(deps RefreshUserTokensDeps) *RefreshUserTokensUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RefreshUserTokensUsecase{deps: deps}
}

// Run is ErrClientNotAuthenticated, ErrRefreshTokenInvalid, ErrRefreshTokenReused or ErrScopeNotGranted
// for a request it refuses. A reused token stops every refresh token of its sign-in, and is recorded
// (ADR-027 §5). Using the refresh token uses the sign-in, which lasts another idle period (ADR-027 §2).
// An app that may no longer sign the person in gets ErrRefreshTokenInvalid (ADR-027 §5).
func (u *RefreshUserTokensUsecase) Run(ctx context.Context, in RefreshUserTokensInput) (_ RefreshUserTokensOutput, err error) {
	defer derrors.Wrap(&err, "session.RefreshUserTokensUsecase.Run")
	client, err := domain.NewClientID(in.ClientID)
	if err != nil {
		return RefreshUserTokensOutput{}, ErrClientNotAuthenticated
	}
	authenticated, err := u.deps.SSOClientPort.Authenticate(ctx, client, in.ClientSecret)
	switch {
	case err != nil:
		return RefreshUserTokensOutput{}, err
	case !authenticated:
		return RefreshUserTokensOutput{}, ErrClientNotAuthenticated
	}
	scopes, err := domain.ParseScopeSet(in.Scope)
	if err != nil {
		return RefreshUserTokensOutput{}, ErrScopeNotGranted
	}
	now := u.deps.Now()
	grant, refreshToken, err := u.rotate(ctx, client, in.RefreshToken, now)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	err = u.deps.SignInRepository.Update(ctx, grant.SignIn(), func(_ context.Context, s *domain.SignIn) error {
		if !s.Allows(grant, now, u.deps.SignInIdle) {
			return ErrRefreshTokenInvalid
		}
		return s.Use(now, u.deps.SignInIdle)
	})
	if errors.Is(err, domain.ErrSignInNotFound) {
		return RefreshUserTokensOutput{}, ErrRefreshTokenInvalid
	}
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	allowed, err := u.deps.SSOClientPort.MaySignIn(ctx, client, grant.Account(), grant.Scopes())
	switch {
	case err != nil:
		return RefreshUserTokensOutput{}, err
	case !allowed:
		return RefreshUserTokensOutput{}, ErrRefreshTokenInvalid
	}
	person, err := u.deps.SubjectReaderPort.Subject(ctx, grant.Account())
	switch {
	case err != nil:
		return RefreshUserTokensOutput{}, err
	case person == nil:
		return RefreshUserTokensOutput{}, ErrRefreshTokenInvalid
	}
	narrowed, err := grant.Narrowed(scopes)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	id, err := domain.NewTokenID(random)
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	tokens, err := domain.NewUserTokens(narrowed, *person, domain.UserTokenSettings{
		Audience: u.deps.ResourceAudience, Lifetime: u.deps.AccessTokenLifetime,
	}, id, now)
	if errors.Is(err, domain.ErrAccountDeactivated) {
		return RefreshUserTokensOutput{}, ErrRefreshTokenInvalid
	}
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	accessToken, err := u.deps.StandardAccessTokenCodecPort.Issue(ctx, tokens.Access())
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	idToken, err := u.deps.IDTokenSignerPort.Sign(ctx, tokens.IDToken())
	if err != nil {
		return RefreshUserTokensOutput{}, err
	}
	if err := u.deps.AuditLogPort.Record(ctx, userTokensIssued(tokens.Access(), grantRefreshToken)); err != nil {
		return RefreshUserTokensOutput{}, err
	}
	return RefreshUserTokensOutput{
		AccessToken: accessToken, Token: tokens.Access(), IDToken: idToken, RefreshToken: refreshToken,
	}, nil
}

// rotate replaces the refresh token and returns its grant and the new token. A reused token stops
// every refresh token of its sign-in, and is recorded.
func (u *RefreshUserTokensUsecase) rotate(ctx context.Context, client domain.ClientID, presented string, now time.Time) (domain.AuthorizationGrant, string, error) {
	hash, err := domain.NewRefreshTokenHash(secret.Hash(presented))
	if presented == "" || err != nil {
		return domain.AuthorizationGrant{}, "", ErrRefreshTokenInvalid
	}
	next, err := secret.RandomString(refreshTokenLength)
	if err != nil {
		return domain.AuthorizationGrant{}, "", err
	}
	nextHash, err := domain.NewRefreshTokenHash(secret.Hash(next))
	if err != nil {
		return domain.AuthorizationGrant{}, "", err
	}
	var (
		rotated *domain.RefreshToken
		grant   domain.AuthorizationGrant
	)
	err = u.deps.RefreshTokenRepository.UpdateByHash(ctx, hash, func(_ context.Context, t *domain.RefreshToken) error {
		rotated = t
		var err error
		grant, err = t.Rotate(client, hash, nextHash, now)
		return err
	})
	if errors.Is(err, ErrRefreshTokenReused) {
		if err := u.deps.RefreshTokenRepository.StopAllOf(ctx, rotated.Grant().SignIn(), now); err != nil {
			return domain.AuthorizationGrant{}, "", err
		}
		if err := u.deps.AuditLogPort.Record(ctx, refreshTokenReused(rotated, client)); err != nil {
			return domain.AuthorizationGrant{}, "", err
		}
	}
	if err != nil {
		return domain.AuthorizationGrant{}, "", err
	}
	return grant, next, nil
}

// refreshTokenReused names the app that sent the token again, which may not be the one it was issued to.
func refreshTokenReused(t *domain.RefreshToken, sentBy domain.ClientID) audit.Event {
	return audit.Event{
		Actor: audit.AnonymousActor, Action: actionIssueUserTokens,
		Target: &audit.Target{Type: "users", ID: strconv.FormatInt(t.Grant().Account().Int64(), 10)}, Result: audit.Failure, Reason: reasonRefreshTokenReused,
		Details: map[string]any{"client_id": sentBy.String(), "issued_to": t.Grant().Client().String()},
	}
}

const reasonRefreshTokenReused = "refresh_token_reused"
