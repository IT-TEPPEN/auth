package teppenauth

import (
	"context"
	"sync"
	"time"
)

const (
	// The access token of a session is replaced as often, so what the person or the API's owner took back
	// stops here as soon as the sign-in would.
	keepAPITokensFor = 5 * time.Minute
	renewBefore      = time.Minute
)

// apiTokens are those this process holds for the APIs of other apps, each traded for the access token
// of a session.
type apiTokens struct {
	authApp *authApp

	mu   sync.Mutex
	kept map[apiTokenKey]keptToken
}

type apiTokenKey struct{ accessToken, apiIdentifier string }

type keptToken struct {
	token string
	until time.Time
}

func newAPITokens(authApp *authApp) *apiTokens {
	return &apiTokens{authApp: authApp, kept: map[apiTokenKey]keptToken{}}
}

func (t *apiTokens) get(ctx context.Context, accessToken, apiIdentifier string) (string, error) {
	key := apiTokenKey{accessToken, apiIdentifier}
	askedAt := time.Now()
	t.mu.Lock()
	kept := t.kept[key]
	t.mu.Unlock()
	if askedAt.Before(kept.until) {
		return kept.token, nil
	}
	token, lasts, err := t.authApp.trade(ctx, accessToken, apiIdentifier)
	if err != nil {
		return "", err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for other, kept := range t.kept {
		if !askedAt.Before(kept.until) {
			delete(t.kept, other)
		}
	}
	t.kept[key] = keptToken{token: token, until: askedAt.Add(min(keepAPITokensFor, lasts-renewBefore))}
	return token, nil
}
