// Package kms protects stored secrets with envelope encryption (ADR-021 §5, ADR-016 §3): each
// secret is encrypted with its own data key, and the data key is encrypted with a master key held
// outside the database. A leaked database alone does not reveal the secrets.
//
// Contexts' infra use Envelope (Seal, Open), Sealed and ErrDecrypt; the rest is for KeyService
// implementations (ADR-021 §5).
package kms

import (
	"context"
	"errors"
	"log/slog"
)

// DataKeySize is the size of a data key in bytes (AES-256).
const DataKeySize = 32

// ErrDecrypt means the ciphertext, the encrypted data key or the encryption context does not
// match: the data was changed, moved to another row, or encrypted under another master key.
var ErrDecrypt = errors.New("復号できません")

// KeyService holds the master key. Implementations live in subpackages (local, and AWS KMS), and
// only cmd/server and config import them (archtest). Contexts' infra never gets a KeyService: it
// gets an Envelope.
//
// The encryption context is bound to the encrypted data key: Decrypt fails unless it gets the same
// context. Put in it what identifies the secret (e.g. kid and purpose), never the secret itself.
type KeyService interface {
	GenerateDataKey(ctx context.Context, encryptionContext map[string]string) (DataKey, error)
	// Decrypt returns the plaintext data key, or ErrDecrypt.
	Decrypt(ctx context.Context, encryptedKey []byte, encryptionContext map[string]string) ([]byte, error)
}

// DataKey is a data key in plaintext, to use once and drop, and encrypted under the master key,
// to store.
type DataKey struct {
	Plaintext []byte
	Encrypted []byte
}

// LogValue keeps the plaintext key out of the logs (ADR-012).
func (DataKey) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }
