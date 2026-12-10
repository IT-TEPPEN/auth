// Package local is a KeyService whose master key comes from the environment (LOCAL_KMS_KEY). The
// master key sits next to the data it protects, so it is for development and tests only:
// config.Check refuses it in production.
package local

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/internal/aad"
)

// prefix marks data keys wrapped here, so that one wrapped by AWS KMS fails as kms.ErrDecrypt
// instead of being read as garbage.
var prefix = []byte("local1:")

type KeyService struct {
	aead cipher.AEAD
}

var _ kms.KeyService = (*KeyService)(nil)

// ParseKey reads LOCAL_KMS_KEY: 32 bytes in standard base64 (e.g. `openssl rand -base64 32`).
func ParseKey(s string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("base64 として読めません: %w", err)
	}
	if len(key) != kms.DataKeySize {
		return nil, fmt.Errorf("%d バイトにしてください（%d バイト）", kms.DataKeySize, len(key))
	}
	return key, nil
}

var errKeySize = errors.New("マスター鍵の長さが正しくありません")

func New(masterKey []byte) (*KeyService, error) {
	if len(masterKey) != kms.DataKeySize {
		return nil, errKeySize
	}
	block, err := aes.NewCipher(masterKey)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &KeyService{aead: aead}, nil
}

func (l *KeyService) GenerateDataKey(_ context.Context, encryptionContext map[string]string) (kms.DataKey, error) {
	key := make([]byte, kms.DataKeySize)
	nonce := make([]byte, l.aead.NonceSize())
	if _, err := rand.Read(key); err != nil {
		return kms.DataKey{}, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return kms.DataKey{}, err
	}
	wrapped := append(bytes.Clone(prefix), nonce...)
	wrapped = l.aead.Seal(wrapped, nonce, key, aad.Encode(encryptionContext))
	return kms.DataKey{Plaintext: key, Encrypted: wrapped}, nil
}

func (l *KeyService) Decrypt(_ context.Context, encryptedKey []byte, encryptionContext map[string]string) ([]byte, error) {
	rest, ok := bytes.CutPrefix(encryptedKey, prefix)
	if !ok || len(rest) < l.aead.NonceSize() {
		return nil, kms.ErrDecrypt
	}
	nonce, sealed := rest[:l.aead.NonceSize()], rest[l.aead.NonceSize():]
	key, err := l.aead.Open(nil, nonce, sealed, aad.Encode(encryptionContext))
	if err != nil {
		return nil, kms.ErrDecrypt
	}
	return key, nil
}
