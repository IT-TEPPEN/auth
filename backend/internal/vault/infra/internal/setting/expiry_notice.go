// Package setting holds what decides the vault's settings. For now each is fixed in code.
package setting

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// FixedExpiryNotice implements app.ExpiryNoticePort with domain.DefaultExpiryNotice, until
// administrators can set it.
type FixedExpiryNotice struct{}

func NewFixedExpiryNotice() *FixedExpiryNotice { return &FixedExpiryNotice{} }

func (FixedExpiryNotice) ExpiryNotice(context.Context) (_ domain.ExpiryNotice, err error) {
	defer derrors.Wrap(&err, "vault.FixedExpiryNotice.ExpiryNotice")
	return domain.DefaultExpiryNotice, nil
}
