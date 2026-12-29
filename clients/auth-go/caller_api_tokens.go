package teppenauth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
)

// callerAPITokens are those this app goes on to the APIs of other apps with, as the person it is called
// for: each traded for the token it was called with (the auth app's ADR-010 §2.1). Only for an approved
// app.
type callerAPITokens struct {
	app    *registeredApp
	tokens *apiTokens
}

func newCallerAPITokens(app *registeredApp) *callerAPITokens {
	t := &callerAPITokens{app: app}
	t.tokens = newAPITokens(t.trade)
	return t
}

// get: token is of a person. The error is a Refusal if there is no token for api to have.
func (t *callerAPITokens) get(ctx context.Context, token string, api OtherAPI) (string, error) {
	given, err := t.tokens.get(ctx, token, api.Identifier)
	if err == nil {
		return given, nil
	}
	var unanswered *authAppError
	var notApproved *appNotApprovedError
	if !errors.As(err, &unanswered) && !errors.As(err, &notApproved) {
		return "", err
	}
	slog.Error("teppen-auth: no token for the API of another app", "api", api.Identifier, "error", err)
	switch {
	case refusedWith(err, "invalid_request"):
		return "", &Refusal{http.StatusUnauthorized, "トークンが使えなくなっています。", `Bearer error="invalid_token"`}
	case refusedWith(err, "invalid_target"):
		return "", &Refusal{http.StatusForbidden, "このアプリは、人の代わりにほかのアプリを使うことを許されていません。", ""}
	}
	return "", &Refusal{http.StatusServiceUnavailable, "認証アプリから、ほかのアプリを使うためのトークンを取れません。", ""}
}

func (t *callerAPITokens) trade(ctx context.Context, token, apiIdentifier string) (issuedToken, error) {
	// No scope: all that is granted there, as of who is signed in.
	return t.app.token(ctx, func(key *appKey) (url.Values, error) {
		assertion, err := key.assertion(t.app.appID, t.app.appID, t.app.oauth2.issuerURL)
		return url.Values{
			"grant_type":            {"urn:ietf:params:oauth:grant-type:token-exchange"},
			"subject_token":         {token},
			"subject_token_type":    {"urn:ietf:params:oauth:token-type:access_token"},
			"resource":              {apiIdentifier},
			"client_assertion_type": {clientAssertionType},
			"client_assertion":      {assertion},
		}, err
	}, "invalid_client")
}
