package token

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

var (
	_ app.LegacyAccessTokenCodecPort  = (*Manager)(nil)
	_ app.LegacyRefreshTokenCodecPort = (*Manager)(nil)
)

type Claims = map[string]any

// Manager signs and verifies one kind of token with RS256.
// An unknown or expired signing key is reported as domain.ErrTokenInvalid.
type Manager struct {
	keys     *Keys
	issuer   string
	lifetime time.Duration
	now      func() time.Time
}

func NewManager(keys *Keys, issuer string, lifetime time.Duration) *Manager {
	return &Manager{keys: keys, issuer: issuer, lifetime: lifetime, now: time.Now}
}

func (m *Manager) Keys() *Keys { return m.keys }

func (m *Manager) Lifetime() time.Duration { return m.lifetime }

// Encode adds jti, token_type, iss, iat and exp, as the Python version does.
func (m *Manager) Encode(ctx context.Context, claims Claims) (_ string, err error) {
	defer derrors.Wrap(&err, "session.Manager.Encode")
	key, err := m.keys.signer(ctx)
	if err != nil {
		return "", err
	}
	now := m.now()
	c := Claims{}
	for k, v := range claims {
		c[k] = v
	}
	c["jti"] = uuid.NewString()
	c["token_type"] = string(m.keys.purpose)
	c["iss"] = m.issuer
	c["iat"] = now.Unix()
	c["exp"] = now.Add(m.lifetime).Unix()

	t := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims(c))
	t.Header["kid"] = key.kid
	return t.SignedString(key.private)
}

func (m *Manager) Decode(ctx context.Context, raw string, audience *domain.Audience) (_ Claims, err error) {
	defer derrors.Wrap(&err, "session.Manager.Decode")
	if raw == "" {
		return nil, domain.ErrTokenMissing
	}
	parserOpts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithTimeFunc(m.now),
		jwt.WithExpirationRequired(),
	}
	if audience != nil {
		parserOpts = append(parserOpts, jwt.WithAudience(audience.String()))
	}
	claims := jwt.MapClaims{}
	_, err = jwt.NewParser(parserOpts...).ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, domain.ErrTokenInvalid
		}
		return m.keys.publicKey(ctx, kid)
	})
	switch {
	case err == nil:
		return claims, nil
	case errors.Is(err, jwt.ErrTokenExpired):
		return nil, domain.ErrTokenExpired
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return nil, domain.ErrTokenAudience
	default:
		// bad signature, malformed token, unknown key (ErrUnknownKey), ...
		return nil, domain.ErrTokenInvalid
	}
}

func (m *Manager) Peek(_ context.Context, raw string) (_ Claims, err error) {
	defer derrors.Wrap(&err, "session.Manager.Peek")
	if raw == "" {
		return nil, domain.ErrTokenMissing
	}
	claims := jwt.MapClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(raw, claims); err != nil {
		return nil, domain.ErrTokenInvalid
	}
	return claims, nil
}

var jwtParser = jwt.NewParser()
