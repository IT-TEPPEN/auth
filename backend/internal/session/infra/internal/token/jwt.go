package token

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

var _ app.TokenCodec = (*Manager)(nil)

// Claims はトークンの中身。
type Claims = map[string]any

// Manager は app.TokenCodec の実装。1 つの種類のトークンを RS256 で発行・検証する。
// 検証のエラーは domain.ErrToken* で返す（署名鍵がないか期限切れなら ErrTokenInvalid）。
type Manager struct {
	keys     *Keys
	issuer   string
	lifetime time.Duration
	now      func() time.Time
}

// NewManager は Manager を作る。
func NewManager(keys *Keys, issuer string, lifetime time.Duration) *Manager {
	return &Manager{keys: keys, issuer: issuer, lifetime: lifetime, now: time.Now}
}

// Keys は、このトークンの署名鍵。
func (m *Manager) Keys() *Keys { return m.keys }

// Lifetime はトークンの有効期間。
func (m *Manager) Lifetime() time.Duration { return m.lifetime }

// Encode は、claims に jti・token_type・iss・iat・exp を足して署名する（Python 版と同じ）。
func (m *Manager) Encode(ctx context.Context, claims Claims) (string, error) {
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

// Decode は app.TokenCodec の実装。
func (m *Manager) Decode(ctx context.Context, raw string, audience *domain.Audience) (Claims, error) {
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
	_, err := jwt.NewParser(parserOpts...).ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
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
		// 署名の不一致、形式の誤り、署名鍵がない（ErrUnknownKey）など
		return nil, domain.ErrTokenInvalid
	}
}

// Peek は app.TokenCodec の実装。
func (m *Manager) Peek(raw string) (Claims, error) {
	if raw == "" {
		return nil, domain.ErrTokenMissing
	}
	claims := jwt.MapClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(raw, claims); err != nil {
		return nil, domain.ErrTokenInvalid
	}
	return claims, nil
}

// jwtParser は、ヘッダーを読むだけのときに使う。
var jwtParser = jwt.NewParser()
