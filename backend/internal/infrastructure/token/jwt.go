package token

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// トークンの検証のエラー
var (
	ErrNoToken         = errors.New("トークンがありません")
	ErrInvalid         = errors.New("トークンが不正です")
	ErrExpired         = errors.New("トークンの期限が切れています")
	ErrInvalidAudience = errors.New("トークンの aud が一致しません")
)

// Claims はトークンの中身。
type Claims = jwt.MapClaims

// Manager は、1 つの種類のトークン（アクセストークン・リフレッシュトークン）を発行・検証する。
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

	t := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
	t.Header["kid"] = key.kid
	return t.SignedString(key.private)
}

// DecodeOptions は検証の設定。
type DecodeOptions struct {
	// Audience は期待する aud。空なら aud を確かめない。
	Audience string
}

// Decode はトークンを検証して中身を返す。
func (m *Manager) Decode(ctx context.Context, raw string, opts DecodeOptions) (Claims, error) {
	if raw == "" {
		return nil, ErrNoToken
	}
	parserOpts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithTimeFunc(m.now),
		jwt.WithExpirationRequired(),
	}
	if opts.Audience != "" {
		parserOpts = append(parserOpts, jwt.WithAudience(opts.Audience))
	}
	claims := Claims{}
	_, err := jwt.NewParser(parserOpts...).ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, ErrInvalid
		}
		return m.keys.publicKey(ctx, kid)
	})
	switch {
	case err == nil:
		return claims, nil
	case errors.Is(err, ErrUnknownKey):
		return nil, ErrUnknownKey
	case errors.Is(err, jwt.ErrTokenExpired):
		return nil, ErrExpired
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return nil, ErrInvalidAudience
	default:
		return nil, ErrInvalid
	}
}

// DecodeUnverified は、署名も期限も確かめずに中身を読む（サインアウトで使う）。
func DecodeUnverified(raw string) (Claims, error) {
	if raw == "" {
		return nil, ErrNoToken
	}
	claims := Claims{}
	if _, _, err := jwt.NewParser().ParseUnverified(raw, claims); err != nil {
		return nil, ErrInvalid
	}
	return claims, nil
}

// jwtParser は、ヘッダーを読むだけのときに使う。
var jwtParser = jwt.NewParser()
