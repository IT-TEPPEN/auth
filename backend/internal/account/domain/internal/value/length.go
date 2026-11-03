package value

import "unicode/utf8"

// checkLength counts characters, not bytes.
func checkLength(s string, min, max int) error {
	n := utf8.RuneCountInString(s)
	switch {
	case n < min:
		return &Violation{Kind: KindTooShort, Min: min}
	case n > max:
		return &Violation{Kind: KindTooLong, Max: max}
	}
	return nil
}
