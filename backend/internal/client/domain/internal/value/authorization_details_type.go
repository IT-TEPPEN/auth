package value

import (
	"regexp"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

const (
	AuthorizationDetailsTypeMaxLength = 64
	// MaxAuthorizationDetailsTypes per API: the types tell kinds of operations apart, and what may be
	// done is inside each.
	MaxAuthorizationDetailsTypes = 10
)

var authorizationDetailsType = regexp.MustCompile(`^[a-z][a-z0-9_.:-]*$`)

// AuthorizationDetailsType is the type of an element of authorization_details (RFC 9396 §2). The API
// decides what the element holds.
type AuthorizationDetailsType struct{ value string }

func NewAuthorizationDetailsType(s string) (AuthorizationDetailsType, error) {
	switch {
	case len(s) > AuthorizationDetailsTypeMaxLength:
		return AuthorizationDetailsType{}, &validation.Violation{Kind: validation.KindTooLong, Max: AuthorizationDetailsTypeMaxLength}
	case !authorizationDetailsType.MatchString(s):
		return AuthorizationDetailsType{}, &validation.Violation{Kind: validation.KindInvalidFormat}
	}
	return AuthorizationDetailsType{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAuthorizationDetailsType(s string) AuthorizationDetailsType {
	return AuthorizationDetailsType{value: s}
}

func (t AuthorizationDetailsType) String() string { return t.value }

func AuthorizationDetailsTypeStrings(types []AuthorizationDetailsType) []string {
	out := make([]string, len(types))
	for i, t := range types {
		out[i] = t.value
	}
	return out
}
