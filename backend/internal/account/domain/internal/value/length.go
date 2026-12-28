package value

import (
	"unicode/utf8"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// checkLength counts characters, not bytes.
func checkLength(s string, min, max int) error {
	n := utf8.RuneCountInString(s)
	switch {
	case n < min:
		return &validation.Violation{Kind: validation.KindTooShort, Min: min}
	case n > max:
		return &validation.Violation{Kind: validation.KindTooLong, Max: max}
	}
	return nil
}
