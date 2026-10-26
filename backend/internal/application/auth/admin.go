package auth

import (
	"context"
	"fmt"
	"log"

	"github.com/IT-TEPPEN/auth/internal/domain/account"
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
			if a, err = s.newAdmin(email, plain); err != nil {
				return err
			}
			if err := s.d.Accounts.Create(ctx, a); err != nil {
				return err
			}
			result.AccountCreated, result.ProfileCreated = true, true
			return nil
		}
		if a.Initialized() {
			return nil
		}
		if err := s.d.Accounts.AddProfile(ctx, a.ID, account.AdminProfile()); err != nil {
			return err
		}
		a.MakeAdmin()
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

func (s *Service) newAdmin(email, plain string) (*account.Account, error) {
	e, err := account.NewEmail(email)
	if err != nil {
		return nil, fmt.Errorf("APP_ADMIN_EMAIL が正しくありません: %w", err)
	}
	pw, err := account.NewPassword(plain)
	if err != nil {
		return nil, fmt.Errorf("APP_ADMIN_PASSWORD が正しくありません: %w", err)
	}
	hash, err := s.d.Hasher.Hash(pw)
	if err != nil {
		return nil, err
	}
	a := account.CreateByAdmin(e, hash, account.AdminProfile())
	a.MakeAdmin()
	return a, nil
}
