package teppenauth

import (
	"context"
	"net/url"
	"sync"
	"time"
)

// systemUserTokens are those this process holds as the system users of the app. Only for an approved app.
type systemUserTokens struct {
	app *registeredApp

	mu     sync.Mutex
	tokens map[systemUserTokenKey]*systemUserToken
}

type systemUserTokenKey struct{ systemUserID, apiIdentifier string }

func newSystemUserTokens(app *registeredApp) *systemUserTokens {
	return &systemUserTokens{app: app, tokens: map[systemUserTokenKey]*systemUserToken{}}
}

func (t *systemUserTokens) of(systemUserID, apiIdentifier string) *systemUserToken {
	key := systemUserTokenKey{systemUserID, apiIdentifier}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.tokens[key] == nil {
		t.tokens[key] = &systemUserToken{issue: func(ctx context.Context) (issuedToken, error) {
			return t.issue(ctx, key)
		}}
	}
	return t.tokens[key]
}

func (t *systemUserTokens) issue(ctx context.Context, key systemUserTokenKey) (issuedToken, error) {
	return t.app.token(ctx, func(signing *appKey) (url.Values, error) {
		assertion, err := signing.assertion(t.app.appID, key.systemUserID, t.app.oauth2.issuerURL)
		return url.Values{
			"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
			"assertion":  {assertion},
			"resource":   {key.apiIdentifier},
		}, err
	}, "invalid_grant")
}

// systemUserToken is the app's token for an API, as one of its system users (the auth app's ADR-026 §8).
type systemUserToken struct {
	issue func(context.Context) (issuedToken, error)

	mu     sync.Mutex
	latest *issuing // nil if there is none to use
}

// issuing is one request to the auth app, which is enough for all who wait for the token.
type issuing struct {
	done    chan struct{} // closed once the rest is there
	token   string
	renewAt time.Time
	err     error
}

func (t *systemUserToken) get(ctx context.Context) (string, error) {
	latest := t.current(ctx)
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-latest.done:
		return latest.token, latest.err
	}
}

func (t *systemUserToken) current(ctx context.Context) *issuing {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.latest != nil {
		select {
		case <-t.latest.done:
			// A failure is not kept: the next request asks again.
			if t.latest.err == nil && time.Now().Before(t.latest.renewAt) {
				return t.latest
			}
		default:
			return t.latest
		}
	}
	asked := &issuing{done: make(chan struct{})}
	t.latest = asked
	go func() {
		defer close(asked.done)
		askedAt := time.Now()
		// It goes on when the request it is for ends: others use the token too.
		issued, err := t.issue(context.WithoutCancel(ctx))
		asked.token, asked.renewAt, asked.err = issued.token, askedAt.Add(issued.lasts-renewBefore), err
	}()
	return asked
}

// discard: token was refused. Another request may have got a new one since.
func (t *systemUserToken) discard(token string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.latest == nil {
		return
	}
	select {
	case <-t.latest.done:
		if t.latest.token == token {
			t.latest = nil
		}
	default:
	}
}
