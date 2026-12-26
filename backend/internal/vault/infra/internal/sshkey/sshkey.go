// Package sshkey reads SSH keys with golang.org/x/crypto/ssh.
package sshkey

import (
	"context"
	"crypto/x509"
	"errors"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
)

// CryptoSSHKeyChecker implements app.SSHKeyCheckerPort.
type CryptoSSHKeyChecker struct{}

func NewCryptoSSHKeyChecker() *CryptoSSHKeyChecker { return &CryptoSSHKeyChecker{} }

func (CryptoSSHKeyChecker) CheckPublicKey(_ context.Context, publicKey string) (err error) {
	defer derrors.Wrap(&err, "vault.CryptoSSHKeyChecker.CheckPublicKey")
	key, _, _, rest, parseErr := ssh.ParseAuthorizedKey([]byte(publicKey))
	// A line with options before the key (as in authorized_keys) is not a key alone.
	if parseErr != nil || len(rest) > 0 || !strings.HasPrefix(publicKey, key.Type()+" ") {
		return app.ErrNotSSHKey
	}
	return nil
}

func (CryptoSSHKeyChecker) CheckPrivateKey(_ context.Context, privateKey, passphrase string) (err error) {
	defer derrors.Wrap(&err, "vault.CryptoSSHKeyChecker.CheckPrivateKey")
	_, parseErr := ssh.ParseRawPrivateKey([]byte(privateKey))
	var missing *ssh.PassphraseMissingError
	switch {
	case parseErr == nil:
		return nil
	case !errors.As(parseErr, &missing):
		return app.ErrNotSSHKey
	case passphrase == "":
		return app.ErrPassphraseMissing
	}
	switch _, openErr := ssh.ParseRawPrivateKeyWithPassphrase([]byte(privateKey), []byte(passphrase)); {
	case openErr == nil:
		return nil
	case errors.Is(openErr, x509.IncorrectPasswordError):
		return app.ErrWrongPassphrase
	default:
		return app.ErrNotSSHKey
	}
}
