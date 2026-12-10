package kms

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"slices"
)

// Sealed is a secret encrypted under its own data key. Store both fields together.
type Sealed struct {
	// EncryptedKey is the data key, encrypted under the master key.
	EncryptedKey []byte
	// Ciphertext is the AES-256-GCM nonce followed by the sealed secret.
	Ciphertext []byte
}

// Seal encrypts plaintext under a new data key. The encryption context is bound both to the data
// key (by the KeyService) and to the ciphertext (as GCM additional data), so Open needs the same
// context: a sealed secret copied to another row does not open there.
func Seal(ctx context.Context, keys KeyService, plaintext []byte, encryptionContext map[string]string) (Sealed, error) {
	dk, err := keys.GenerateDataKey(ctx, encryptionContext)
	if err != nil {
		return Sealed{}, err
	}
	defer clear(dk.Plaintext)
	aead, err := newGCM(dk.Plaintext)
	if err != nil {
		return Sealed{}, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return Sealed{}, err
	}
	return Sealed{
		EncryptedKey: dk.Encrypted,
		Ciphertext:   aead.Seal(nonce, nonce, plaintext, additionalData(encryptionContext)),
	}, nil
}

// Open decrypts s, or returns ErrDecrypt. Errors from the KeyService (e.g. KMS unreachable) are
// returned as they are.
func Open(ctx context.Context, keys KeyService, s Sealed, encryptionContext map[string]string) ([]byte, error) {
	key, err := keys.Decrypt(ctx, s.EncryptedKey, encryptionContext)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	aead, err := newGCM(key)
	if err != nil {
		return nil, ErrDecrypt
	}
	if len(s.Ciphertext) < aead.NonceSize() {
		return nil, ErrDecrypt
	}
	nonce, sealed := s.Ciphertext[:aead.NonceSize()], s.Ciphertext[aead.NonceSize():]
	plaintext, err := aead.Open(nil, nonce, sealed, additionalData(encryptionContext))
	if err != nil {
		return nil, ErrDecrypt
	}
	return plaintext, nil
}

var errKeySize = errors.New("データ鍵の長さが正しくありません")

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != DataKeySize {
		return nil, errKeySize
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// additionalData encodes the context unambiguously: pairs sorted by key, each string prefixed with
// its length, so that {"a": "bc"} and {"ab": "c"} differ.
func additionalData(encryptionContext map[string]string) []byte {
	names := make([]string, 0, len(encryptionContext))
	for k := range encryptionContext {
		names = append(names, k)
	}
	slices.Sort(names)
	var b []byte
	for _, k := range names {
		for _, s := range []string{k, encryptionContext[k]} {
			b = binary.BigEndian.AppendUint32(b, uint32(len(s)))
			b = append(b, s...)
		}
	}
	return b
}
