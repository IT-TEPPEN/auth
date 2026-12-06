package value

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

var ErrInvalidSystemUserID = errors.New("システムユーザーの ID が正しくありません")

// SystemUserID refers to a system user of the systemuser context, which checks its format.
// Here it only has to be present: it becomes the sub of the token.
type SystemUserID struct{ value string }

func NewSystemUserID(s string) (SystemUserID, error) {
	if s == "" {
		return SystemUserID{}, ErrInvalidSystemUserID
	}
	return SystemUserID{value: s}, nil
}

func (id SystemUserID) String() string { return id.value }

func (id SystemUserID) IsZero() bool { return id.value == "" }

// SystemSubject is the owner of a system user's token, read from the systemuser context through a port.
// Its fields are copies of data validated by that context, so they stay plain values.
type SystemSubject struct {
	ID              SystemUserID
	Name            string
	OwnerID         int64
	Active          bool
	Deleted         bool
	ApplicationURLs []string
}

// The secret looks like the Python version's: a prefix and random letters or digits, 256 characters in all.
const (
	temporaryTokenPrefix             = "TEMPORARY-TOKEN-"
	TemporaryTokenSecretRandomLength = 256 - len(temporaryTokenPrefix)
)

var ErrInvalidTemporaryTokenSecret = errors.New("一時トークンの値が正しくありません")

// TemporaryTokenSecret is the value of a temporary token. It is returned once; only its hash is stored.
type TemporaryTokenSecret struct{ value string }

// NewTemporaryTokenSecret builds the secret from random letters or digits (TemporaryTokenSecretRandomLength of them).
func NewTemporaryTokenSecret(random string) (TemporaryTokenSecret, error) {
	if len(random) != TemporaryTokenSecretRandomLength {
		return TemporaryTokenSecret{}, ErrInvalidTemporaryTokenSecret
	}
	for _, r := range random {
		if !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9') {
			return TemporaryTokenSecret{}, ErrInvalidTemporaryTokenSecret
		}
	}
	return TemporaryTokenSecret{value: temporaryTokenPrefix + random}, nil
}

func (s TemporaryTokenSecret) Reveal() string { return s.value }

func (s TemporaryTokenSecret) IsZero() bool { return s.value == "" }

// Hash is the SHA-256 (hex) stored instead of the value.
func (s TemporaryTokenSecret) Hash() TemporaryTokenHash {
	sum := sha256.Sum256([]byte(s.value))
	return TemporaryTokenHash{value: hex.EncodeToString(sum[:])}
}

type TemporaryTokenHash struct{ value string }

func (h TemporaryTokenHash) String() string { return h.value }
