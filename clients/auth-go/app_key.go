package teppenauth

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

// appKey is the key the app proves itself with to the auth app (ES256).
type appKey struct{ private *ecdsa.PrivateKey }

func generateAppKey() (*appKey, error) {
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	return &appKey{private}, err
}

func parseAppKey(text string) (*appKey, error) {
	block, _ := pem.Decode([]byte(text))
	if block == nil {
		return nil, errors.New("not PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	private, ok := parsed.(*ecdsa.PrivateKey)
	if !ok || private.Curve != elliptic.P256() {
		return nil, errors.New("not a key of ES256")
	}
	return &appKey{private}, nil
}

func (k *appKey) pem() (string, error) {
	der, err := x509.MarshalPKCS8PrivateKey(k.private)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), nil
}

func (k *appKey) publicJWK() jose.JSONWebKey { return jose.JSONWebKey{Key: &k.private.PublicKey} }

// thumbprint is that of RFC 7638, as the auth app's screens show it.
func (k *appKey) thumbprint() (string, error) {
	jwk := k.publicJWK()
	hash, err := jwk.Thumbprint(crypto.SHA256)
	return base64.RawURLEncoding.EncodeToString(hash), err
}

func (k *appKey) is(other *appKey) bool { return other != nil && k.private.Equal(other.private) }

// assertion is that of RFC 7523, with the public key in the header for a key the auth app does not know
// yet.
func (k *appKey) assertion(appID, subject, issuerURL string) (string, error) {
	signing := jose.SigningKey{Algorithm: jose.ES256, Key: k.private}
	signer, err := jose.NewSigner(signing, &jose.SignerOptions{EmbedJWK: true})
	if err != nil {
		return "", err
	}
	now := time.Now()
	return jwt.Signed(signer).Claims(jwt.Claims{
		Issuer: appID, Subject: subject, Audience: jwt.Audience{issuerURL},
		IssuedAt: jwt.NewNumericDate(now), Expiry: jwt.NewNumericDate(now.Add(time.Minute)),
	}).Serialize()
}
