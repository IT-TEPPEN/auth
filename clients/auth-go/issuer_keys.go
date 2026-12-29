package teppenauth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	useKeysFor     = time.Hour   // the auth app's Cache-Control
	askAgainAfter  = time.Minute // a token can name any key, so an unknown one must not ask each time
	retryKeysAfter = 5 * time.Second
	clockSkew      = 30 * time.Second
)

// errNoKeys: whether the token is right cannot be told.
var errNoKeys = errors.New("the auth app gives no keys")

// issuerKeys are the keys the auth app signs standard tokens with (its ADR-021).
type issuerKeys struct {
	url    string
	client *http.Client
	now    func() time.Time

	mu         sync.Mutex
	keys       map[string]any
	expireAt   time.Time
	askAgainAt time.Time
}

func newIssuerKeys(issuerURL string) *issuerKeys {
	return &issuerKeys{url: issuerURL + "/.well-known/jwks.json", client: newHTTPClient(5 * time.Second), now: time.Now}
}

// find returns nil if the auth app has no such key.
func (k *issuerKeys) find(id string) (any, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := k.now()
	expired := !now.Before(k.expireAt)
	if !expired && k.keys[id] != nil {
		return k.keys[id], nil
	}
	if now.Before(k.askAgainAt) {
		if expired {
			return nil, errNoKeys
		}
		return nil, nil
	}
	k.askAgainAt = now.Add(retryKeysAfter)
	keys, err := k.fetch()
	if err != nil {
		if expired {
			return nil, fmt.Errorf("%w: %w", errNoKeys, err)
		}
		return nil, nil
	}
	k.keys, k.expireAt, k.askAgainAt = keys, now.Add(useKeysFor), now.Add(askAgainAfter)
	return k.keys[id], nil
}

// fetch goes on when the request it is for ends: others use the keys too.
func (k *issuerKeys) fetch() (map[string]any, error) {
	res, err := k.client.Get(k.url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	var set jose.JSONWebKeySet
	if err := json.NewDecoder(res.Body).Decode(&set); err != nil {
		return nil, err
	}
	keys := map[string]any{}
	for _, key := range set.Keys {
		if key.KeyID != "" && key.IsPublic() {
			keys[key.KeyID] = key.Key
		}
	}
	return keys, nil
}

// read checks a token of the auth app for audience, and writes its claims to claims. The error is
// errNoKeys if it cannot be checked, or else about the token.
func (k *issuerKeys) read(token, issuerURL, audience string, isType func(string) bool, claims any) error {
	parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return err
	}
	header := parsed.Headers[0]
	if typ, _ := header.ExtraHeaders[jose.HeaderType].(string); !isType(typ) {
		return errors.New("another type of token")
	}
	key, err := k.find(header.KeyID)
	if err != nil {
		return err
	}
	if key == nil {
		return errors.New("unknown key")
	}
	var standard jwt.Claims
	if err := parsed.Claims(key, &standard, claims); err != nil {
		return err
	}
	if standard.Expiry == nil || standard.IssuedAt == nil {
		return errors.New("no exp or iat")
	}
	expected := jwt.Expected{Issuer: issuerURL, AnyAudience: jwt.Audience{audience}, Time: k.now()}
	return standard.ValidateWithLeeway(expected, clockSkew)
}

func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
