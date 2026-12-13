// Package usecase combines domain rules with persistence, notifications and transactions.
// Issuing tokens belongs to the session context. It may import only domain, port and the platform packages ADR-007 allows (secret, derrors, audit).
package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type Deps struct {
	Tx             port.Transactor
	Locker         port.Locker
	Accounts       domain.AccountRepository
	PasswordTokens domain.PasswordTokenRepository
	Codes          domain.VerificationCodeRepository
	Hasher         port.PasswordHasherPort
	Audit          port.AuditLogPort
	Organizations  port.OrganizationDirectoryPort
	Sessions       port.SessionRevokerPort
	SystemUsers    port.ManagedSystemUsersPort
	// AdminEmail (APP_ADMIN_EMAIL) is left out of user lists, as in the Python version.
	AdminEmail string
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type Service struct{ d Deps }

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{d: d}
}

// Account is used by the session context to build token claims. Returns nil if not found.
func (s *Service) Account(ctx context.Context, id int64) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.Service.Account")
	accountID, err := domain.NewID(id)
	if err != nil {
		return nil, nil
	}
	return s.d.Accounts.FindByID(ctx, accountID)
}
