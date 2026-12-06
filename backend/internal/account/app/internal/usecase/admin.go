package usecase

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type AdminResult struct {
	AccountCreated bool
	ProfileCreated bool
}

// EnsureAdmin creates the startup admin if missing, as the Python version does:
//   - creates the account (verified email) if no account has the email
//   - adds the "admin" profile and admin flag if the account has no profile
//
// Existing data, including the password, is never overwritten. Concurrent startups create it only once.
func (s *Service) EnsureAdmin(ctx context.Context, email, plain string) (_ AdminResult, err error) {
	defer derrors.Wrap(&err, "account.Service.EnsureAdmin")
	var result AdminResult
	if email == "" {
		return result, nil
	}
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Locker.Lock(ctx, "bootstrap-admin"); err != nil {
			return err
		}
		a, err := s.d.Accounts.FindByEmail(ctx, email)
		if err != nil {
			return err
		}
		if a == nil {
			if a, err = s.newAdmin(ctx, email, plain); err != nil {
				return err
			}
			result.AccountCreated, result.ProfileCreated = true, true
			return s.d.Accounts.Create(ctx, a)
		}
		if a.Initialized() {
			return nil
		}
		if err := a.AddAdminProfile(); err != nil {
			return err
		}
		result.ProfileCreated = true
		return s.d.Accounts.Update(ctx, a)
	})
	if err != nil {
		return AdminResult{}, err
	}
	if result.AccountCreated {
		slog.InfoContext(ctx, "管理者のアカウントを作りました", slog.String("email", email))
	} else if result.ProfileCreated {
		slog.InfoContext(ctx, "管理者のユーザー情報を作りました", slog.String("email", email))
	}
	return result, nil
}

func (s *Service) newAdmin(ctx context.Context, email, plain string) (*domain.Account, error) {
	e, err := domain.NewEmail(email)
	if err != nil {
		return nil, fmt.Errorf("APP_ADMIN_EMAIL が正しくありません: %w", err)
	}
	pw, err := domain.NewPassword(plain)
	if err != nil {
		return nil, fmt.Errorf("APP_ADMIN_PASSWORD が正しくありません: %w", err)
	}
	hash, err := s.d.Hasher.Hash(ctx, pw)
	if err != nil {
		return nil, err
	}
	id, err := s.d.Accounts.NextID(ctx)
	if err != nil {
		return nil, err
	}
	return domain.NewAdmin(id, e, hash)
}
