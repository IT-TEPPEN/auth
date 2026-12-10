package kms

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// localPrefix marks data keys wrapped by Local, so that one wrapped by AWS KMS fails as ErrDecrypt
// instead of being read as garbage.
var localPrefix = []byte("local1:")

// Local wraps data keys with a master key from the environment (LOCAL_KMS_KEY). The master key sits
// next to the data it protects, so it is for development and tests only: config.Check refuses it
// in production.
type Local struct {
	aead cipher.AEAD
}

var _ KeyService = (*Local)(nil)

// ParseLocalKey reads LOCAL_KMS_KEY: 32 bytes in standard base64 (e.g. `openssl rand -base64 32`).
func ParseLocalKey(s string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("base64 として読めません: %w", err)
	}
	if len(key) != DataKeySize {
		return nil, fmt.Errorf("%d バイトにしてください（%d バイト）", DataKeySize, len(key))
	}
	return key, nil
}

func NewLocal(masterKey []byte) (*Local, error) {
	if len(masterKey) != DataKeySize {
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
	return &Local{aead: aead}, nil
}

func (l *Local) GenerateDataKey(_ context.Context, encryptionContext map[string]string) (DataKey, error) {
	key := make([]byte, DataKeySize)
	nonce := make([]byte, l.aead.NonceSize())
	if _, err := rand.Read(key); err != nil {
		return DataKey{}, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return DataKey{}, err
	}
	wrapped := append(bytes.Clone(localPrefix), nonce...)
	wrapped = l.aead.Seal(wrapped, nonce, key, additionalData(encryptionContext))
	return DataKey{Plaintext: key, Encrypted: wrapped}, nil
}

func (l *Local) Decrypt(_ context.Context, encryptedKey []byte, encryptionContext map[string]string) ([]byte, error) {
	rest, ok := bytes.CutPrefix(encryptedKey, localPrefix)
	if !ok || len(rest) < l.aead.NonceSize() {
		return nil, ErrDecrypt
	}
	nonce, sealed := rest[:l.aead.NonceSize()], rest[l.aead.NonceSize():]
	key, err := l.aead.Open(nil, nonce, sealed, additionalData(encryptionContext))
	if err != nil {
		return nil, ErrDecrypt
	}
	return key, nil
}
