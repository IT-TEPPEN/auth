package value

import "errors"

var ErrInvalidID = errors.New("ID が正しくありません")

// ID is issued by the repository and is always >= 1.
// A zero ID{} can still be declared in Go, so receivers check IsZero.
type ID struct{ value int64 }

func NewID(v int64) (ID, error) {
	if v <= 0 {
		return ID{}, ErrInvalidID
	}
	return ID{value: v}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreID(v int64) ID { return ID{value: v} }

func (id ID) Int64() int64 { return id.value }

func (id ID) IsZero() bool { return id.value <= 0 }
