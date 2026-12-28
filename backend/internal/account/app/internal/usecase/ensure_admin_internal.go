package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// EnsureAdminInternalUsecase prepares the startup admin (APP_ADMIN_EMAIL) when the server starts:
//   - creates the account (verified email) if no account has the email
//   - adds the "admin" profile and admin flag if the account has no profile
//
// Existing data, including the password, is never overwritten. Concurrent startups create it once.
// Nothing is recorded in the audit log: it is not an operation by anyone.
type EnsureAdminInternalUsecase struct{ deps EnsureAdminInternalDeps }

type EnsureAdminInternalDeps struct {
	AccountRepository  domain.AccountRepository
	PasswordHasherPort port.PasswordHasherPort
}

type EnsureAdminInternalInput struct {
	// Email empty means no startup admin.
	Email    string
	Password string
}

type EnsureAdminInternalOutput struct {
	AccountCreated bool
	ProfileCreated bool
}

func NewEnsureAdminInternalUsecase(deps EnsureAdminInternalDeps) *EnsureAdminInternalUsecase {
	return &EnsureAdminInternalUsecase{deps: deps}
}

func (u *EnsureAdminInternalUsecase) Run(ctx context.Context, input EnsureAdminInternalInput) (_ EnsureAdminInternalOutput, err error) {
	defer derrors.Wrap(&err, "account.EnsureAdminInternalUsecase.Run")
	if input.Email == "" {
		return EnsureAdminInternalOutput{}, nil
	}
	created, err := u.create(ctx, input)
	if err != nil {
		return EnsureAdminInternalOutput{}, err
	}
	if created {
		slog.InfoContext(ctx, "管理者のアカウントを作りました", slog.String("email", input.Email))
		return EnsureAdminInternalOutput{AccountCreated: true, ProfileCreated: true}, nil
	}
	added, err := u.addProfile(ctx, input.Email)
	if err != nil {
		return EnsureAdminInternalOutput{}, err
	}
	if added {
		slog.InfoContext(ctx, "管理者のユーザー情報を作りました", slog.String("email", input.Email))
	}
	return EnsureAdminInternalOutput{ProfileCreated: added}, nil
}

// create creates the admin's account unless one has the email (also when another startup has just
// created it), and reports whether it did.
func (u *EnsureAdminInternalUsecase) create(ctx context.Context, input EnsureAdminInternalInput) (bool, error) {
	existing, err := u.deps.AccountRepository.FindByEmail(ctx, input.Email)
	if err != nil || existing != nil {
		return false, err
	}
	email, err := domain.NewEmail(input.Email)
	if err != nil {
		return false, fmt.Errorf("APP_ADMIN_EMAIL が正しくありません: %w", err)
	}
	pw, err := domain.NewPassword(input.Password)
	if err != nil {
		return false, fmt.Errorf("APP_ADMIN_PASSWORD が正しくありません: %w", err)
	}
	hash, err := u.deps.PasswordHasherPort.Hash(ctx, pw)
	if err != nil {
		return false, err
	}
	id, err := u.deps.AccountRepository.NextID(ctx)
	if err != nil {
		return false, err
	}
	a, err := domain.NewAdmin(id, email, hash)
	if err != nil {
		return false, err
	}
	err = u.deps.AccountRepository.Create(ctx, a)
	if errors.Is(err, domain.ErrDuplicateEmail) {
		return false, nil
	}
	return err == nil, err
}

// addProfile adds the admin profile to the account with the email if it has none, and reports
// whether it did.
func (u *EnsureAdminInternalUsecase) addProfile(ctx context.Context, email string) (bool, error) {
	a, err := u.deps.AccountRepository.FindByEmail(ctx, email)
	if err != nil || a == nil {
		return false, err
	}
	added := false
	err = u.deps.AccountRepository.Update(ctx, a.ID(), func(_ context.Context, a *domain.Account) error {
		if a.Initialized() {
			return nil
		}
		if err := a.AddAdminProfile(); err != nil {
			return err
		}
		added = true
		return nil
	})
	return added, err
}
