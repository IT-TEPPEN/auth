// Package aad encodes an encryption context as AEAD additional data, the same way for the envelope
// and for KeyService implementations that wrap data keys themselves.
package aad

import (
	"encoding/binary"
	"slices"
)

// Encode is unambiguous: pairs sorted by key, each string prefixed with its length, so that
// {"a": "bc"} and {"ab": "c"} differ.
func Encode(encryptionContext map[string]string) []byte {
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
