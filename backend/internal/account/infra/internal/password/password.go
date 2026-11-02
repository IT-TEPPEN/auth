// Package password は、パスワードのハッシュを作り、照合する（app.PasswordHasher の実装）。
//
// 新しく保存するパスワードは argon2id で、PHC 形式の文字列にする:
//
//	$argon2id$v=19$m=19456,t=2,p=1$<salt(base64)>$<hash(base64)>
//
// Python 版から移したパスワードは、Python 版と同じ「salt + パスワード」の SHA-256 で照合する:
//
//	$legacy-sha256$<salt>$<hex>
//
// 移したパスワードは、照合に成功したときに NeedsRehash が true になるので、
// argon2id で作り直して保存し直す。
package password

import (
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
)

// OWASP Password Storage Cheat Sheet の推奨値
const (
	argonMemoryKiB = 19 * 1024
	argonTime      = 2
	argonThreads   = 1
	argonKeyLen    = 32
	argonSaltLen   = 16
)

const legacyPrefix = "$legacy-sha256$"

// ErrUnknownFormat は、ハッシュの形式がわからないときのエラー。
var ErrUnknownFormat = errors.New("パスワードのハッシュの形式がわかりません")

// Hash は、パスワードを argon2id でハッシュにする。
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

// Verify は、パスワードがハッシュと一致するかを返す。
// needsRehash が true なら、Hash で作り直して保存し直すとよい。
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

// Legacy は、Python 版の salt とハッシュ（authentications.password）を、保存する形式にする。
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

// Hasher は app.PasswordHasher の実装。
type Hasher struct{}

var _ app.PasswordHasher = Hasher{}

// Hash は app.PasswordHasher の実装（argon2id）。
func (Hasher) Hash(p domain.Password) (domain.PasswordHash, error) {
	h, err := Hash(p.Plain())
	if err != nil {
		return domain.PasswordHash{}, err
	}
	return domain.NewPasswordHash(h)
}

// Verify は app.PasswordHasher の実装。
func (Hasher) Verify(hash domain.PasswordHash, plain string) (ok, needsRehash bool, err error) {
	return Verify(hash.String(), plain)
}
