package value

import (
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// RotationInterval is how often the auth app rotates a secret by itself; the zero value is never.
type RotationInterval struct{ days int }

var rotationIntervalDays = []int{30, 90, 180, 365}

// NewRotationInterval names the field days.
func NewRotationInterval(days int) (RotationInterval, error) {
	if !slices.Contains(rotationIntervalDays, days) {
		return RotationInterval{}, validation.NewError("days", validation.Violation{Kind: validation.KindNotOneOf})
	}
	return RotationInterval{days: days}, nil
}

// RestoreRotationInterval: nil is never. Restore... skips validation; only this context's domain and
// infra may call it (checked by archtest).
func RestoreRotationInterval(days *int) RotationInterval {
	if days == nil {
		return RotationInterval{}
	}
	return RotationInterval{days: *days}
}

func (r RotationInterval) IsZero() bool { return r.days == 0 }

// Days is nil for never.
func (r RotationInterval) Days() *int {
	if r.IsZero() {
		return nil
	}
	return &r.days
}

// After is the start of the day (UTC) to rotate on a secret of the given time, whatever hour that was:
// a daily job would otherwise be a day late when it runs a little earlier than the last time.
func (r RotationInterval) After(secretSince time.Time) time.Time {
	return secretSince.UTC().Truncate(24*time.Hour).AddDate(0, 0, r.days)
}
