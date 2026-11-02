// Package derrors adds the failing operation to an error, as golang.org/x/pkgsite/internal/derrors does.
//
//	func (r *Accounts) FindByID(ctx context.Context, id domain.ID) (_ *domain.Account, err error) {
//		defer derrors.Wrap(&err, "Accounts.FindByID(%d)", id.Int64())
//
// The cause stays in the chain (%w), so errors.Is and errors.As still work.
package derrors

import "fmt"

// Wrap prefixes *errp with the operation if it is not nil.
func Wrap(errp *error, format string, args ...any) {
	if *errp != nil {
		*errp = fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), *errp)
	}
}
