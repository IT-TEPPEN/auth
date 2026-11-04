package value

import (
	"math"
	"time"
)

// TimeUnit is a unit of an access key's lifetime. A month is 30 days and a year 365 days, as in the Python version.
type TimeUnit struct {
	name    string
	seconds int64
}

var (
	Second = TimeUnit{name: "second", seconds: 1}
	Minute = TimeUnit{name: "minute", seconds: 60}
	Hour   = TimeUnit{name: "hour", seconds: 60 * 60}
	Day    = TimeUnit{name: "day", seconds: 60 * 60 * 24}
	Month  = TimeUnit{name: "month", seconds: 60 * 60 * 24 * 30}
	Year   = TimeUnit{name: "year", seconds: 60 * 60 * 24 * 365}
)

var timeUnits = []TimeUnit{Second, Minute, Hour, Day, Month, Year}

func ParseTimeUnit(s string) (TimeUnit, error) {
	for _, u := range timeUnits {
		if u.name == s {
			return u, nil
		}
	}
	return TimeUnit{}, &ValidationError{Field: "expires_in_unit", Kind: KindInvalidChoice}
}

func (u TimeUnit) String() string { return u.name }

// TimeUnitNames lists the accepted units, for error messages.
func TimeUnitNames() []string {
	names := make([]string, 0, len(timeUnits))
	for _, u := range timeUnits {
		names = append(names, u.name)
	}
	return names
}

// KeyLifetime is how long an access key stays valid. The zero value means the key never expires.
type KeyLifetime struct{ d time.Duration }

// NewKeyLifetime reads expires_in and expires_in_unit as the Python version does:
// no amount (or 0) means no expiry and the unit is then ignored; an amount needs a unit and must be positive.
func NewKeyLifetime(amount *int64, unit *string) (KeyLifetime, error) {
	if amount == nil || *amount == 0 {
		return KeyLifetime{}, nil
	}
	if unit == nil {
		return KeyLifetime{}, &ValidationError{Field: "expires_in_unit", Kind: KindRequired}
	}
	u, err := ParseTimeUnit(*unit)
	if err != nil {
		return KeyLifetime{}, err
	}
	if *amount < 0 {
		return KeyLifetime{}, &ValidationError{Field: "expires_in", Kind: KindNotPositive}
	}
	if *amount > math.MaxInt64/int64(time.Second)/u.seconds {
		return KeyLifetime{}, &ValidationError{Field: "expires_in", Kind: KindTooLarge}
	}
	return KeyLifetime{d: time.Duration(*amount*u.seconds) * time.Second}, nil
}

// ExpiresAt returns false if the key never expires.
func (l KeyLifetime) ExpiresAt(issuedAt time.Time) (time.Time, bool) {
	if l.d == 0 {
		return time.Time{}, false
	}
	return issuedAt.Add(l.d), true
}
