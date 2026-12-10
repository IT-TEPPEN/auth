package kms_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
)

func newLocal(t *testing.T, masterKey []byte) *local.KeyService {
	t.Helper()
	l, err := local.New(masterKey)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func newEnvelope(t *testing.T, keys kms.KeyService) *kms.Envelope {
	t.Helper()
	e, err := kms.NewEnvelope(keys)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

var (
	masterKey  = bytes.Repeat([]byte{1}, kms.DataKeySize)
	keyContext = map[string]string{"kid": "k1", "purpose": "standard_access_token"}
)

func TestSealAndOpen(t *testing.T) {
	ctx := context.Background()
	e := newEnvelope(t, newLocal(t, masterKey))
	secret := []byte("-----BEGIN PRIVATE KEY-----")
	s, err := e.Seal(ctx, secret, keyContext)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(s.Ciphertext, secret) || bytes.Contains(s.EncryptedKey, secret) {
		t.Error("the secret is stored in plaintext")
	}
	got, err := e.Open(ctx, s, map[string]string{"purpose": "standard_access_token", "kid": "k1"})
	if err != nil || !bytes.Equal(got, secret) {
		t.Errorf("Open = %q, %v", got, err)
	}

	again, _ := e.Seal(ctx, secret, keyContext)
	if bytes.Equal(again.EncryptedKey, s.EncryptedKey) || bytes.Equal(again.Ciphertext, s.Ciphertext) {
		t.Error("two seals share a data key or a nonce")
	}
}

func TestOpenRejects(t *testing.T) {
	ctx := context.Background()
	e := newEnvelope(t, newLocal(t, masterKey))
	other := newEnvelope(t, newLocal(t, bytes.Repeat([]byte{7}, kms.DataKeySize)))
	flip := func(b []byte, i int) []byte {
		b = bytes.Clone(b)
		b[i] ^= 1
		return b
	}
	same := func(s kms.Sealed) kms.Sealed { return s }
	for name, tc := range map[string]struct {
		envelope *kms.Envelope
		change   func(kms.Sealed) kms.Sealed
		context  map[string]string
	}{
		// a secret copied to another key's row
		"another context":    {e, same, map[string]string{"kid": "k2", "purpose": "standard_access_token"}},
		"no context":         {e, same, nil},
		"another master key": {other, same, keyContext},
		"changed ciphertext": {e, func(s kms.Sealed) kms.Sealed { s.Ciphertext = flip(s.Ciphertext, len(s.Ciphertext)-1); return s }, keyContext},
		"changed data key":   {e, func(s kms.Sealed) kms.Sealed { s.EncryptedKey = flip(s.EncryptedKey, len(s.EncryptedKey)-1); return s }, keyContext},
		"short ciphertext":   {e, func(s kms.Sealed) kms.Sealed { s.Ciphertext = s.Ciphertext[:3]; return s }, keyContext},
		"data key of another kind": {e, func(s kms.Sealed) kms.Sealed {
			s.EncryptedKey = s.EncryptedKey[len("local1:"):]
			return s
		}, keyContext},
	} {
		s, err := e.Seal(ctx, []byte("secret"), keyContext)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tc.envelope.Open(ctx, tc.change(s), tc.context); !errors.Is(err, kms.ErrDecrypt) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// Each secret has its own data key: a ciphertext moved next to another data key does not open.
func TestSwappedCiphertextDoesNotOpen(t *testing.T) {
	ctx := context.Background()
	e := newEnvelope(t, newLocal(t, masterKey))
	a, _ := e.Seal(ctx, []byte("a"), keyContext)
	b, _ := e.Seal(ctx, []byte("b"), keyContext)
	if _, err := e.Open(ctx, kms.Sealed{EncryptedKey: a.EncryptedKey, Ciphertext: b.Ciphertext}, keyContext); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("err = %v", err)
	}
}

// The ciphertext is bound to the context on its own too, in case a KeyService does not bind it
// to the data key.
func TestCiphertextIsBoundToTheContext(t *testing.T) {
	ctx := context.Background()
	e := newEnvelope(t, ignoresContext{newLocal(t, masterKey)})
	s, err := e.Seal(ctx, []byte("secret"), keyContext)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Open(ctx, s, map[string]string{"kid": "k2"}); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("err = %v", err)
	}
}

type ignoresContext struct{ l *local.KeyService }

func (i ignoresContext) GenerateDataKey(ctx context.Context, _ map[string]string) (kms.DataKey, error) {
	return i.l.GenerateDataKey(ctx, nil)
}
func (i ignoresContext) Decrypt(ctx context.Context, key []byte, _ map[string]string) ([]byte, error) {
	return i.l.Decrypt(ctx, key, nil)
}

func TestKeyServiceErrorsPassThrough(t *testing.T) {
	down := errors.New("kms unreachable")
	e := newEnvelope(t, failing{down})
	if _, err := e.Seal(context.Background(), []byte("x"), nil); !errors.Is(err, down) {
		t.Errorf("Seal: %v", err)
	}
	if _, err := e.Open(context.Background(), kms.Sealed{}, nil); !errors.Is(err, down) {
		t.Errorf("Open: %v", err)
	}
}

type failing struct{ err error }

func (f failing) GenerateDataKey(context.Context, map[string]string) (kms.DataKey, error) {
	return kms.DataKey{}, f.err
}
func (f failing) Decrypt(context.Context, []byte, map[string]string) ([]byte, error) {
	return nil, f.err
}

func TestEnvelopeNeedsAKeyService(t *testing.T) {
	if _, err := kms.NewEnvelope(nil); err == nil {
		t.Error("no error without a KeyService")
	}
}

func TestDataKeyIsNotLogged(t *testing.T) {
	var b strings.Builder
	slog.New(slog.NewJSONHandler(&b, nil)).Info("x", "key", kms.DataKey{Plaintext: []byte("plain-secret")})
	if strings.Contains(b.String(), "plain-secret") || strings.Contains(b.String(), fmt.Sprint([]byte("plain-secret"))) {
		t.Error(b.String())
	}
}
