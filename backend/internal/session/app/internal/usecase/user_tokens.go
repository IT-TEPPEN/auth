package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// The steps that the grants of a person's tokens share: the authorization code and the refresh token
// (POST /oauth2/token), and the authorization request. Each takes the ports it uses.

// The grant_type of a person's tokens, in the audit log.
const (
	grantAuthorizationCode = "authorization_code"
	grantRefreshToken      = "refresh_token"
)

// refreshTokenLength gives a token of more than 256 bits; refreshTokenIDLength an ID of more than
// 128 bits.
const (
	refreshTokenLength   = 43
	refreshTokenIDLength = 22
)

// authenticateClient is ErrClientNotAuthenticated unless the client_id names an app that signs people
// in and the app authenticated as the client context requires.
func authenticateClient(ctx context.Context, clients port.SSOClientPort, rawID, clientSecret string) (domain.ClientID, error) {
	id, err := domain.NewClientID(rawID)
	if err != nil {
		return domain.ClientID{}, ErrClientNotAuthenticated
	}
	ok, err := clients.Authenticate(ctx, id, clientSecret)
	switch {
	case err != nil:
		return domain.ClientID{}, err
	case !ok:
		return domain.ClientID{}, ErrClientNotAuthenticated
	}
	return id, nil
}

// allowedToSignIn: the app may sign the person in with the scopes, because an administrator approved
// it or the person allowed it every one of them (ADR-026 §3, §5). The authorization request and the
// refresh token both ask, so that withdrawing either stops the app at its next refresh.
func allowedToSignIn(ctx context.Context, consents port.ConsentPort, client *port.SSOClient, id domain.ClientID, account domain.AccountID, scopes domain.ScopeSet) (bool, error) {
	if client.Approved {
		return true, nil
	}
	return consents.Given(ctx, id, account, scopes)
}

func newTokenID() (domain.TokenID, error) {
	random, err := secret.RandomString(tokenIDLength)
	if err != nil {
		return domain.TokenID{}, err
	}
	return domain.NewTokenID(random)
}

// newRefreshTokenValue returns a new refresh token and the hash that is kept of it.
func newRefreshTokenValue() (string, domain.RefreshTokenHash, error) {
	token, err := secret.RandomString(refreshTokenLength)
	if err != nil {
		return "", domain.RefreshTokenHash{}, err
	}
	hash, err := domain.NewRefreshTokenHash(secret.Hash(token))
	return token, hash, err
}

type signedUserTokens struct{ access, id string }

func signUserTokens(ctx context.Context, accessTokens port.StandardAccessTokenCodecPort, idTokens port.IDTokenSignerPort, tokens domain.UserTokens) (signedUserTokens, error) {
	access, err := accessTokens.Issue(ctx, tokens.Access())
	if err != nil {
		return signedUserTokens{}, err
	}
	id, err := idTokens.Sign(ctx, tokens.IDToken())
	if err != nil {
		return signedUserTokens{}, err
	}
	return signedUserTokens{access: access, id: id}, nil
}

func userTokensIssued(token domain.StandardAccessToken, grantType string) audit.Event {
	account, _ := token.Subject().AccountID()
	return audit.Event{
		Actor: audit.UserActor(account.Int64()), Action: actionIssueUserTokens,
		Target: &audit.Target{Type: "users", ID: token.Subject().String()}, Result: audit.Success,
		Details: map[string]any{
			"grant_type": grantType, "jti": token.JWTID().String(), "client_id": token.Client().String(),
			"aud": token.Audience().String(), "scope": token.Scopes().String(),
		},
	}
}
