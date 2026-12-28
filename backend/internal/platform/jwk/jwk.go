// Package jwk reads public keys as JWKs (RFC 7517) of the kinds an app may sign with.
package jwk

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
)

const minRSABits = 2048

// jwk holds the members read; private members are refused, so that a private key sent by mistake
// is neither used nor stored.
type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv,omitempty"`
	N   string `json:"n,omitempty"`
	E   string `json:"e,omitempty"`
	X   string `json:"x,omitempty"`
	Y   string `json:"y,omitempty"`
	D   string `json:"d,omitempty"`
}

// Parse returns the public key and its canonical JWK: the required members in lexicographic order
// (RFC 7638 §3), which is also what is stored.
func Parse(raw []byte) (crypto.PublicKey, []byte, error) {
	var k jwk
	if err := json.Unmarshal(raw, &k); err != nil {
		return nil, nil, err
	}
	if k.D != "" {
		return nil, nil, errors.New("the jwk holds a private key")
	}
	switch k.Kty {
	case "RSA":
		n, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, nil, err
		}
		e, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil || len(e) == 0 || len(e) > 4 {
			return nil, nil, errors.New("bad RSA exponent")
		}
		public := &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
		if public.N.BitLen() < minRSABits || public.E < 3 || public.E%2 == 0 {
			return nil, nil, errors.New("weak RSA key")
		}
		return public, canonical(`{"e":%q,"kty":"RSA","n":%q}`, k.E, k.N), nil
	case "EC":
		if k.Crv != "P-256" {
			return nil, nil, errors.New("only P-256")
		}
		x, errX := base64.RawURLEncoding.DecodeString(k.X)
		y, errY := base64.RawURLEncoding.DecodeString(k.Y)
		if errX != nil || errY != nil || len(x) != 32 || len(y) != 32 {
			return nil, nil, errors.New("bad EC point")
		}
		public, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), append(append([]byte{4}, x...), y...))
		if err != nil {
			return nil, nil, err
		}
		return public, canonical(`{"crv":"P-256","kty":"EC","x":%q,"y":%q}`, k.X, k.Y), nil
	case "OKP":
		x, err := base64.RawURLEncoding.DecodeString(k.X)
		if k.Crv != "Ed25519" || err != nil || len(x) != ed25519.PublicKeySize {
			return nil, nil, errors.New("only Ed25519")
		}
		return ed25519.PublicKey(x), canonical(`{"crv":"Ed25519","kty":"OKP","x":%q}`, k.X), nil
	}
	return nil, nil, fmt.Errorf("key type %q", k.Kty)
}

func canonical(format string, members ...any) []byte { return fmt.Appendf(nil, format, members...) }

// Thumbprint is that of a canonical JWK (RFC 7638).
func Thumbprint(canonical []byte) string {
	sum := sha256.Sum256(canonical)
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
