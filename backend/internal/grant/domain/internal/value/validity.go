package value

import (
	"errors"
	"time"
)

var ErrInvalidValidity = errors.New("許可の期間が正しくありません")

// Validity is from when until when a grant stands.
type Validity struct{ from, until time.Time }

func NewValidity(from, until time.Time) (Validity, error) {
	if from.IsZero() || !until.After(from) {
		return Validity{}, ErrInvalidValidity
	}
	return Validity{from: from.UTC(), until: until.UTC()}, nil
}

func (v Validity) From() time.Time { return v.from }

func (v Validity) Until() time.Time { return v.until }

func (v Validity) IsZero() bool { return v.from.IsZero() }
