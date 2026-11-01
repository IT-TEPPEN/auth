package usecase

import (
	"context"
	"fmt"
	"log"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
)

// AdminResult は EnsureAdmin で作ったもの。
type AdminResult struct {
	AccountCreated bool
	ProfileCreated bool
}

// EnsureAdmin は、起動時に、管理者がいなければ作る（Python 版と同じ）。
//
//   - email のアカウントがなければ、メールアドレス検証済みで作る（メールアドレスとパスワードは、ほかと同じ決まりで確かめる）
//   - そのアカウントにユーザー情報がなければ、「admin」で作り、管理者にする
//
// すでにあるものは変更しない（パスワードも上書きしない）。複数のサーバーが同時に起動しても、作るのは 1 回だけ。
func (s *Service) EnsureAdmin(ctx context.Context, email, plain string) (AdminResult, error) {
	var result AdminResult
	if email == "" {
		return result, nil
	}
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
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
		log.Printf("管理者のアカウントを作りました: %s", email)
	} else if result.ProfileCreated {
		log.Printf("管理者のユーザー情報を作りました: %s", email)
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
	hash, err := s.d.Hasher.Hash(pw)
	if err != nil {
		return nil, err
	}
	id, err := s.d.Accounts.NextID(ctx)
	if err != nil {
		return nil, err
	}
	return domain.NewAdmin(id, e, hash)
}
