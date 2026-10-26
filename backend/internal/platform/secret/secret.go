// Package secret は、秘密の値（トークンやコード）を作り、保存用のハッシュにする。I/O はしない。
package secret

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// RandomString は、英数字のランダムな文字列を作る（暗号用の乱数を使う）。
func RandomString(n int) (string, error) {
	b := make([]byte, n)
	max := big.NewInt(int64(len(alphabet)))
	for i := range b {
		r, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = alphabet[r.Int64()]
	}
	return string(b), nil
}

// RandomDigits は、n 桁の数字の文字列を作る。
func RandomDigits(n int) (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	r, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", n, r.Int64()), nil
}

// Hash は、秘密の値を保存するときのハッシュ（SHA-256 の 16 進）。値そのものは保存しない。
func Hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
