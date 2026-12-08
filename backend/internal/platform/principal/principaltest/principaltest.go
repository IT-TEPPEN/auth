// Package principaltest builds principals in tests, where an invalid ID is a mistake in the test.
package principaltest

import "github.com/IT-TEPPEN/auth/internal/platform/principal"

// User panics for an account ID below 1.
func User(accountID int64, admin bool) principal.Principal {
	p, err := principal.User(accountID, admin)
	if err != nil {
		panic(err)
	}
	return p
}
