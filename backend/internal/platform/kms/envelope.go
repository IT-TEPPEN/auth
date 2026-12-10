package kms

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/kms/internal/aad"
)

// Sealed is a secret encrypted under its own data key. Store both fields together.
type Sealed struct {
	// EncryptedKey is the data key, encrypted under the master key.
	EncryptedKey []byte
	// Ciphertext is the AES-256-GCM nonce followed by the sealed secret.
	Ciphertext []byte
}

// Envelope is what contexts' infra receives: it seals and opens secrets and hides the
// KeyService, which only cmd/server chooses and passes in.
type Envelope struct {
	keys KeyService
}

func NewEnvelope(keys KeyService) (*Envelope, error) {
	if keys == nil {
		return nil, errNoKeyService
	}
	return &Envelope{keys: keys}, nil
}

var errNoKeyService = errors.New("マスター鍵（KMS）が設定されていません")

// Seal encrypts plaintext under a new data key. The encryption context is bound both to the data
// key (by the KeyService) and to the ciphertext (as GCM additional data), so Open needs the same
// context: a sealed secret copied to another row does not open there.
func (e *Envelope) Seal(ctx context.Context, plaintext []byte, encryptionContext map[string]string) (Sealed, error) {
	dk, err := e.keys.GenerateDataKey(ctx, encryptionContext)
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
		Ciphertext:   aead.Seal(nonce, nonce, plaintext, aad.Encode(encryptionContext)),
	}, nil
}

// Open decrypts s, or returns ErrDecrypt. Errors from the KeyService (e.g. KMS unreachable) are
// returned as they are.
func (e *Envelope) Open(ctx context.Context, s Sealed, encryptionContext map[string]string) ([]byte, error) {
	key, err := e.keys.Decrypt(ctx, s.EncryptedKey, encryptionContext)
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
	plaintext, err := aead.Open(nil, nonce, sealed, aad.Encode(encryptionContext))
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
