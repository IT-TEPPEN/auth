package kms

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func newTestLocal(t *testing.T) *Local {
	t.Helper()
	key, err := ParseLocalKey("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	if err != nil {
		t.Fatal(err)
	}
	l, err := NewLocal(key)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

var keyContext = map[string]string{"kid": "k1", "purpose": "standard_access_token"}

func TestSealAndOpen(t *testing.T) {
	ctx := context.Background()
	l := newTestLocal(t)
	secret := []byte("-----BEGIN PRIVATE KEY-----")
	s, err := Seal(ctx, l, secret, keyContext)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(s.Ciphertext, secret) || bytes.Contains(s.EncryptedKey, secret) {
		t.Error("the secret is stored in plaintext")
	}
	got, err := Open(ctx, l, s, map[string]string{"purpose": "standard_access_token", "kid": "k1"})
	if err != nil || !bytes.Equal(got, secret) {
		t.Errorf("Open = %q, %v", got, err)
	}

	again, _ := Seal(ctx, l, secret, keyContext)
	if bytes.Equal(again.EncryptedKey, s.EncryptedKey) || bytes.Equal(again.Ciphertext, s.Ciphertext) {
		t.Error("two seals share a data key or a nonce")
	}
}

func TestOpenRejects(t *testing.T) {
	ctx := context.Background()
	l := newTestLocal(t)
	other, err := NewLocal(bytes.Repeat([]byte{7}, DataKeySize))
	if err != nil {
		t.Fatal(err)
	}
	flip := func(b []byte, i int) []byte {
		b = bytes.Clone(b)
		b[i] ^= 1
		return b
	}
	for name, tc := range map[string]struct {
		keys    KeyService
		change  func(Sealed) Sealed
		context map[string]string
	}{
		// a secret copied to another key's row
		"another context":          {l, func(s Sealed) Sealed { return s }, map[string]string{"kid": "k2", "purpose": "standard_access_token"}},
		"no context":               {l, func(s Sealed) Sealed { return s }, nil},
		"another master key":       {other, func(s Sealed) Sealed { return s }, keyContext},
		"changed ciphertext":       {l, func(s Sealed) Sealed { s.Ciphertext = flip(s.Ciphertext, len(s.Ciphertext)-1); return s }, keyContext},
		"changed data key":         {l, func(s Sealed) Sealed { s.EncryptedKey = flip(s.EncryptedKey, len(s.EncryptedKey)-1); return s }, keyContext},
		"short ciphertext":         {l, func(s Sealed) Sealed { s.Ciphertext = s.Ciphertext[:3]; return s }, keyContext},
		"data key of another kind": {l, func(s Sealed) Sealed { s.EncryptedKey = s.EncryptedKey[len(localPrefix):]; return s }, keyContext},
	} {
		s, err := Seal(ctx, l, []byte("secret"), keyContext)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Open(ctx, tc.keys, tc.change(s), tc.context); !errors.Is(err, ErrDecrypt) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// Each secret has its own data key: a ciphertext moved next to another data key does not open.
func TestSwappedCiphertextDoesNotOpen(t *testing.T) {
	ctx := context.Background()
	l := newTestLocal(t)
	a, _ := Seal(ctx, l, []byte("a"), keyContext)
	b, _ := Seal(ctx, l, []byte("b"), keyContext)
	if _, err := Open(ctx, l, Sealed{EncryptedKey: a.EncryptedKey, Ciphertext: b.Ciphertext}, keyContext); !errors.Is(err, ErrDecrypt) {
		t.Errorf("err = %v", err)
	}
}

// The ciphertext is bound to the context on its own too, in case a KeyService does not bind it
// to the data key.
func TestCiphertextIsBoundToTheContext(t *testing.T) {
	ctx := context.Background()
	keys := ignoresContext{newTestLocal(t)}
	s, err := Seal(ctx, keys, []byte("secret"), keyContext)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(ctx, keys, s, map[string]string{"kid": "k2"}); !errors.Is(err, ErrDecrypt) {
		t.Errorf("err = %v", err)
	}
}

type ignoresContext struct{ l *Local }

func (i ignoresContext) GenerateDataKey(ctx context.Context, _ map[string]string) (DataKey, error) {
	return i.l.GenerateDataKey(ctx, nil)
}
func (i ignoresContext) Decrypt(ctx context.Context, key []byte, _ map[string]string) ([]byte, error) {
	return i.l.Decrypt(ctx, key, nil)
}

func TestKeyServiceErrorsPassThrough(t *testing.T) {
	down := errors.New("kms unreachable")
	if _, err := Seal(context.Background(), failing{down}, []byte("x"), nil); !errors.Is(err, down) {
		t.Errorf("Seal: %v", err)
	}
	if _, err := Open(context.Background(), failing{down}, Sealed{}, nil); !errors.Is(err, down) {
		t.Errorf("Open: %v", err)
	}
}

type failing struct{ err error }

func (f failing) GenerateDataKey(context.Context, map[string]string) (DataKey, error) {
	return DataKey{}, f.err
}
func (f failing) Decrypt(context.Context, []byte, map[string]string) ([]byte, error) {
	return nil, f.err
}

func TestAdditionalDataIsUnambiguous(t *testing.T) {
	if bytes.Equal(additionalData(map[string]string{"a": "bc"}), additionalData(map[string]string{"ab": "c"})) {
		t.Error("different contexts encode the same")
	}
	if !bytes.Equal(additionalData(map[string]string{"x": "1", "y": "2"}), additionalData(map[string]string{"y": "2", "x": "1"})) {
		t.Error("the order of the map changes the encoding")
	}
}

func TestParseLocalKey(t *testing.T) {
	for _, s := range []string{"", "AAECAwQFBgcICQoLDA0ODw==", "not base64!"} {
		if _, err := ParseLocalKey(s); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
	if _, err := NewLocal(make([]byte, 16)); err == nil {
		t.Error("NewLocal took a 16-byte key")
	}
}

func TestDataKeyIsNotLogged(t *testing.T) {
	var b strings.Builder
	slog.New(slog.NewJSONHandler(&b, nil)).Info("x", "key", DataKey{Plaintext: []byte("plain-secret")})
	if strings.Contains(b.String(), "plain-secret") || strings.Contains(b.String(), fmt.Sprint([]byte("plain-secret"))) {
		t.Error(b.String())
	}
}
