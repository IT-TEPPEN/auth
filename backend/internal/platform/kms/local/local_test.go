package local

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/kms"
)

func TestParseKey(t *testing.T) {
	if key, err := ParseKey("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="); err != nil || len(key) != kms.DataKeySize {
		t.Errorf("ParseKey = %v, %v", key, err)
	}
	for _, s := range []string{"", "AAECAwQFBgcICQoLDA0ODw==", "not base64!"} {
		if _, err := ParseKey(s); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
	if _, err := New(make([]byte, 16)); err == nil {
		t.Error("New took a 16-byte key")
	}
}

func TestDataKeyRoundTrip(t *testing.T) {
	ctx := context.Background()
	l, err := New(bytes.Repeat([]byte{1}, kms.DataKeySize))
	if err != nil {
		t.Fatal(err)
	}
	c := map[string]string{"kid": "k1"}
	dk, err := l.GenerateDataKey(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(dk.Plaintext) != kms.DataKeySize || bytes.Contains(dk.Encrypted, dk.Plaintext) {
		t.Errorf("data key = %+v", dk)
	}
	got, err := l.Decrypt(ctx, dk.Encrypted, c)
	if err != nil || !bytes.Equal(got, dk.Plaintext) {
		t.Errorf("Decrypt = %v, %v", got, err)
	}
	if _, err := l.Decrypt(ctx, dk.Encrypted, map[string]string{"kid": "k2"}); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("another context: %v", err)
	}
	if _, err := l.Decrypt(ctx, []byte("aws-kms-blob"), c); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("another kind: %v", err)
	}
}
