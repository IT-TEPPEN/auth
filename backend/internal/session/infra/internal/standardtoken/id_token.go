package standardtoken

import (
	"context"
	"errors"

	"github.com/golang-jwt/jwt/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// typIDToken: ID tokens are told apart from access tokens (at+jwt) by typ (ADR-020 §3).
const typIDToken = "JWT"

var (
	_ app.IDTokenSignerPort     = (*IDTokens)(nil)
	_ app.IDTokenHintReaderPort = (*IDTokens)(nil)
)

// IDTokens signs ID tokens with the keys of the standard JWKS, and reads them back as hints.
type IDTokens struct {
	keys   *SigningKeyCache
	issuer string
}

// issuer is ISSUER_URL, which config.Check has verified.
func NewIDTokens(keys *SigningKeyCache, issuer string) (*IDTokens, error) {
	if issuer == "" {
		return nil, errNoIssuer
	}
	return &IDTokens{keys: keys, issuer: issuer}, nil
}

var errZeroIDToken = errors.New("空の ID トークンには署名しません")

func (t *IDTokens) Sign(ctx context.Context, tok domain.IDToken) (_ string, err error) {
	defer derrors.Wrap(&err, "session.IDTokens.Sign")
	if tok.IsZero() {
		return "", errZeroIDToken
	}
	key, err := t.keys.signing()
	if err != nil {
		return "", err
	}
	claims := domain.IDTokenClaims(tok)
	claims["iss"] = t.issuer
	return signJWS(key, typIDToken, claims)
}

var errNotIDToken = errors.New("ID トークンではありません")

// Read checks the signature, typ and iss, but not exp: an app may hold on to an ID token for longer
// than it lasts (RP-Initiated Logout §2). A key no longer in the JWKS cannot check it.
func (t *IDTokens) Read(ctx context.Context, raw string) (_ domain.IDTokenHint, err error) {
	defer derrors.Wrap(&err, "session.IDTokens.Read")
	parser := jwt.NewParser(jwt.WithValidMethods(standardAlgorithms), jwt.WithoutClaimsValidation())
	claims := jwt.MapClaims{}
	tok, err := parser.ParseWithClaims(raw, claims, func(tok *jwt.Token) (any, error) { return keyFor(t.keys, tok) })
	if err != nil {
		return domain.IDTokenHint{}, rejection(err)
	}
	if typ, _ := tok.Header["typ"].(string); typ != typIDToken {
		return domain.IDTokenHint{}, invalid(errNotIDToken)
	}
	if iss, _ := claims.GetIssuer(); iss != t.issuer {
		return domain.IDTokenHint{}, invalid(errNotIDToken)
	}
	sub, _ := claims.GetSubject()
	subject, err := domain.ParseTokenSubject(sub)
	if err != nil {
		return domain.IDTokenHint{}, invalid(err)
	}
	account, ok := subject.AccountID()
	if !ok {
		return domain.IDTokenHint{}, invalid(errNotIDToken)
	}
	aud, _ := claims.GetAudience()
	if len(aud) != 1 {
		return domain.IDTokenHint{}, invalid(errNotIDToken)
	}
	client, err := domain.NewClientID(aud[0])
	if err != nil {
		return domain.IDTokenHint{}, invalid(err)
	}
	hint, err := domain.NewIDTokenHint(account, client)
	if err != nil {
		return domain.IDTokenHint{}, invalid(err)
	}
	return hint, nil
}
