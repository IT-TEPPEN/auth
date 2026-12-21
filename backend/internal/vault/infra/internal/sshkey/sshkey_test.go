package sshkey

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/IT-TEPPEN/auth/internal/vault/app"
)

func keys(t *testing.T) (publicKey, plain, locked string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	lockedBlock, err := ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte("open sesame"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshPub))) + " me@laptop", string(pem.EncodeToMemory(block)), string(pem.EncodeToMemory(lockedBlock))
}

func TestCheckPublicKey(t *testing.T) {
	publicKey, _, _ := keys(t)
	checker := NewCryptoSSHKeyChecker()
	if err := checker.CheckPublicKey(context.Background(), publicKey); err != nil {
		t.Errorf("a public key: %v", err)
	}
	for _, s := range []string{"ssh-ed25519 AAAA", "gitlab.internal " + publicKey, `command="x" ` + publicKey, "ssh-rsa " + strings.Fields(publicKey)[1]} {
		if err := checker.CheckPublicKey(context.Background(), s); !errors.Is(err, app.ErrNotSSHKey) {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestCheckPrivateKey(t *testing.T) {
	publicKey, plain, locked := keys(t)
	checker := NewCryptoSSHKeyChecker()
	ctx := context.Background()
	for _, c := range []struct {
		key, passphrase string
		want            error
	}{
		{plain, "", nil},
		{plain, "unused", nil},
		{locked, "open sesame", nil},
		{locked, "", app.ErrPassphraseMissing},
		{locked, "wrong", app.ErrWrongPassphrase},
		{publicKey, "", app.ErrNotSSHKey},
		{plain[:len(plain)/2], "", app.ErrNotSSHKey},
	} {
		if err := checker.CheckPrivateKey(ctx, c.key, c.passphrase); !errors.Is(err, c.want) || (c.want == nil && err != nil) {
			t.Errorf("CheckPrivateKey(%.20q, %q) = %v, want %v", c.key, c.passphrase, err, c.want)
		}
	}
}
