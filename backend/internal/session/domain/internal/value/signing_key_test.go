package value

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"
)

func TestKeyPurpose(t *testing.T) {
	p, err := ParseKeyPurpose("standard_access_token")
	if err != nil || p != StandardAccessTokenKeys {
		t.Errorf("ParseKeyPurpose = %v, %v", p, err)
	}
	for _, s := range []string{"", "access_token", "refresh_token"} { // the legacy purposes are not these keys
		if _, err := ParseKeyPurpose(s); !errors.Is(err, ErrInvalidKeyPurpose) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
	if w := StandardAccessTokenKeys.VerifyWindow(); w != time.Hour+5*time.Minute {
		t.Errorf("VerifyWindow = %v", w)
	}
}

func TestKeyID(t *testing.T) {
	if _, err := NewKeyID("0b9e6c1e-7d0a-4a4f-9a51-2f7a3c9d1e11"); err != nil {
		t.Error(err)
	}
	for _, s := range []string{"", "with space", "改行", string(make([]byte, 256))} {
		if _, err := NewKeyID(s); !errors.Is(err, ErrInvalidKeyID) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
}

func TestRS256PublicKey(t *testing.T) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	k, err := NewRS256PublicKey(&private.PublicKey)
	if err != nil || k.Algorithm() != "RS256" || !k.RSA().Equal(&private.PublicKey) {
		t.Fatalf("NewRS256PublicKey = %+v, %v", k, err)
	}
	// The value holds its own copy.
	k.RSA().N.SetInt64(1)
	private.PublicKey.N.SetInt64(1)
	if k.RSA().N.BitLen() < 2048 {
		t.Error("the key changed from outside")
	}

	weak, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	for name, key := range map[string]*rsa.PublicKey{"nil": nil, "1024 bits": &weak.PublicKey} {
		if _, err := NewRS256PublicKey(key); !errors.Is(err, ErrInvalidPublicKey) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
