// Package password hashes and verifies passwords.
//
// New passwords use argon2id in PHC format:
//
//	$argon2id$v=19$m=19456,t=2,p=1$<salt(base64)>$<hash(base64)>
//
// Passwords migrated from the Python version keep its SHA-256 of salt + password:
//
//	$legacy-sha256$<salt>$<hex>
//
// Verify reports needsRehash for them, so they are rehashed with argon2id on sign-in.
package password

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// Values recommended by the OWASP Password Storage Cheat Sheet.
const (
	argonMemoryKiB = 19 * 1024
	argonTime      = 2
	argonThreads   = 1
	argonKeyLen    = 32
	argonSaltLen   = 16
)

const legacyPrefix = "$legacy-sha256$"

var ErrUnknownFormat = errors.New("パスワードのハッシュの形式がわかりません")

func Hash(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoryKiB, argonTime, argonThreads,
		b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

func Verify(encoded, password string) (ok, needsRehash bool, err error) {
	switch {
	case strings.HasPrefix(encoded, "$argon2id$"):
		ok, err = verifyArgon2id(encoded, password)
		return ok, false, err
	case strings.HasPrefix(encoded, legacyPrefix):
		ok, err = verifyLegacy(encoded, password)
		return ok, ok, err
	default:
		return false, false, ErrUnknownFormat
	}
}

// Legacy converts the Python version's salt and hash (authentications.password) into the stored format.
func Legacy(salt, sha256Hex string) string {
	return legacyPrefix + salt + "$" + sha256Hex
}

var b64 = base64.RawStdEncoding

func verifyArgon2id(encoded, password string) (bool, error) {
	// "", "argon2id", "v=19", "m=...,t=...,p=...", salt, hash
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return false, ErrUnknownFormat
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrUnknownFormat
	}
	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, ErrUnknownFormat
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, ErrUnknownFormat
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false, ErrUnknownFormat
	}
	got := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

func verifyLegacy(encoded, password string) (bool, error) {
	rest := strings.TrimPrefix(encoded, legacyPrefix)
	i := strings.LastIndex(rest, "$")
	if i < 0 {
		return false, ErrUnknownFormat
	}
	salt, wantHex := rest[:i], rest[i+1:]
	want, err := hex.DecodeString(wantHex)
	if err != nil {
		return false, ErrUnknownFormat
	}
	got := sha256.Sum256([]byte(salt + password))
	return subtle.ConstantTimeCompare(got[:], want) == 1, nil
}

type Argon2PasswordHasher struct{}

var _ app.PasswordHasherPort = Argon2PasswordHasher{}

// argon2 cannot be interrupted, so ctx is only checked before hashing.
func (Argon2PasswordHasher) Hash(ctx context.Context, p domain.Password) (_ domain.PasswordHash, err error) {
	defer derrors.Wrap(&err, "account.Argon2PasswordHasher.Hash")
	if err := ctx.Err(); err != nil {
		return domain.PasswordHash{}, err
	}
	h, err := Hash(p.Reveal())
	if err != nil {
		return domain.PasswordHash{}, err
	}
	return domain.NewPasswordHash(h)
}

func (Argon2PasswordHasher) Verify(ctx context.Context, hash domain.PasswordHash, plain string) (ok, needsRehash bool, err error) {
	defer derrors.Wrap(&err, "account.Argon2PasswordHasher.Verify")
	if err := ctx.Err(); err != nil {
		return false, false, err
	}
	return Verify(hash.Reveal(), plain)
}
