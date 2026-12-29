package teppenauth

import (
	"context"
	"fmt"
	"net/url"
)

const clientAssertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer" // RFC 7523 §2.2

// registeredApp is this app, as registered on the auth app, with the key it proves itself with.
type registeredApp struct {
	appID  string
	oauth2 *oauth2Endpoints
	keys   *appKeyRepository
}

func registeredAppFromEnvironment(store KeyStore) (*registeredApp, error) {
	env, err := readEnvironment("アプリの承認", "AUTH_ISSUER_URL", "AUTH_APP_ID")
	if err != nil {
		return nil, err
	}
	keys := &appKeyRepository{appID: env[1], store: store}
	return &registeredApp{appID: env[1], oauth2: newOAuth2Endpoints(env[0]), keys: keys}, nil
}

// AppNotApprovedError: the app needs the approval of an administrator of the auth app (its ADR-026 §8).
type AppNotApprovedError struct{ appID, issuerURL string }

func (e *AppNotApprovedError) Error() string {
	return fmt.Sprintf("アプリ %s は、認証アプリで承認されていません。%s/apps/%s で申し込んでください", e.appID, e.issuerURL, e.appID)
}

// keep puts a newly approved key in the place of the one before.
func (a *registeredApp) keep(ctx context.Context, approval approval) error {
	if key := approval.newlyApproved(); key != nil {
		return a.keys.approveNext(ctx, key)
	}
	return nil
}

// token returns the one the auth app gives for form, signed with the approved key. keyRefused is the
// error code by which the auth app refuses the key.
func (a *registeredApp) token(
	ctx context.Context, form func(*appKey) (url.Values, error), keyRefused string,
) (issuedToken, error) {
	keys, err := a.keys.find(ctx)
	if err != nil {
		return issuedToken{}, err
	}
	var refused error
	if keys.approved != nil {
		var issued issuedToken
		if issued, refused = a.ask(ctx, form, keys.approved); !refusedWith(refused, keyRefused) {
			return issued, refused
		}
	}
	// Perhaps the next key has been approved since.
	approval, err := a.approval(ctx)
	if err != nil {
		return issuedToken{}, err
	}
	if err := a.keep(ctx, approval); err != nil {
		return issuedToken{}, err
	}
	now := approval.usable()
	if now == nil {
		return issuedToken{}, &AppNotApprovedError{a.appID, a.oauth2.issuerURL}
	}
	if now.is(keys.approved) {
		return issuedToken{}, refused // not about the key
	}
	return a.ask(ctx, form, now)
}

func (a *registeredApp) ask(
	ctx context.Context, form func(*appKey) (url.Values, error), key *appKey,
) (issuedToken, error) {
	signed, err := form(key)
	if err != nil {
		return issuedToken{}, err
	}
	var answer tokenAnswer
	if err := a.oauth2.post(ctx, "/oauth2/token", "", signed, &answer); err != nil {
		return issuedToken{}, err
	}
	return answer.issued()
}
