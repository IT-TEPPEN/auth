// Package usecase は、account のユースケース（サインアップ、サインイン、パスワード再設定、
// メールアドレス検証、ユーザー作成、起動時の管理者作成）と、そのエラーをまとめる。
//
// 業務のルールは domain にあり、ここでは、それらを組み合わせて、保存・通知・トランザクションを扱う。
// トークンの発行は session コンテキストの役目なので、ここでは扱わない。
// import してよいのは、domain（入り口）・port・platform/secret だけ。
package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// Deps は Service が使うもの。
type Deps struct {
	Tx             port.Transactor
	Locker         port.Locker
	Accounts       domain.Repository
	Attempts       domain.SignInAttempts
	PasswordTokens domain.PasswordTokens
	Codes          domain.VerificationCodes
	Hasher         port.PasswordHasher
	Notifier       port.Notifier
	// APHost は、メール本文のリンクのホスト名（AP_HOST）。
	APHost string
	// Now は今の時刻（テストで差し替える）。nil なら time.Now。
	Now func() time.Time
}

// Service は account のユースケース。
type Service struct{ d Deps }

// NewService は Service を作る。
func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{d: d}
}

// Actor は、サインインを確かめた、操作する人（アクセストークンの値）。
type Actor struct {
	AccountID int64
	IsAdmin   bool
}

// Origin はリクエストの送り元。
type Origin struct {
	IP        string
	UserAgent string
}

// SignUp は、自分でアカウントを作る。
func (s *Service) SignUp(ctx context.Context, emailIn, passwordIn string) (*domain.Account, error) {
	email, pw, err := domain.ValidateSignUp(emailIn, passwordIn)
	if err != nil {
		return nil, err
	}
	hash, err := s.d.Hasher.Hash(pw)
	if err != nil {
		return nil, err
	}
	var a *domain.Account
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		id, err := s.d.Accounts.NextID(ctx)
		if err != nil {
			return err
		}
		if a, err = domain.SignUp(id, email, hash); err != nil {
			return err
		}
		if err := s.d.Accounts.Create(ctx, a); err != nil {
			return err
		}
		// Python 版と同じく、サインアップも成功した試行として記録する（送り元は記録しない）
		return s.d.Attempts.Record(ctx, domain.SucceededAttempt(email.String(), domain.NewOrigin("", "")))
	})
	if err != nil {
		return nil, err
	}
	return a, nil
}

// SignIn は、メールアドレスとパスワードを確かめ、サインインしたアカウントを返す。
// 3 回続けて間違えると警告を、5 回続けて間違えるとロックして知らせる。
func (s *Service) SignIn(ctx context.Context, email, plain string, from Origin) (*domain.Account, error) {
	origin := domain.NewOrigin(from.IP, from.UserAgent)
	fail := func(reason domain.FailureReason) error {
		if err := s.d.Attempts.Record(ctx, domain.FailedAttempt(email, reason, origin)); err != nil {
			return err
		}
		return ErrSignInFailed
	}

	a, err := s.d.Accounts.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, fail(domain.FailureEmailNotFound)
	}
	if !a.CanSignIn() {
		return nil, fail(domain.FailureLocked)
	}
	ok, rehash, err := s.d.Hasher.Verify(a.PasswordHash(), plain)
	if err != nil {
		return nil, err
	}
	if !ok {
		if err := fail(domain.FailurePasswordIncorrect); !errors.Is(err, ErrSignInFailed) {
			return nil, err
		}
		if err := s.handleConsecutiveFailures(ctx, a); err != nil {
			return nil, err
		}
		return nil, ErrSignInFailed
	}

	if err := s.d.Attempts.Record(ctx, domain.SucceededAttempt(email, origin)); err != nil {
		return nil, err
	}
	// Python 版から移したパスワードは、新しい方式で保存し直す
	if rehash {
		if pw, err := domain.NewPassword(plain); err == nil {
			if hash, err := s.d.Hasher.Hash(pw); err == nil && a.Rehash(hash) == nil {
				if err := s.d.Accounts.Update(ctx, a); err != nil {
					return nil, err
				}
			}
		}
	}
	return a, nil
}

func (s *Service) handleConsecutiveFailures(ctx context.Context, a *domain.Account) error {
	recent, err := s.d.Attempts.RecentResults(ctx, a.Email().String(), domain.LockAfterFailures)
	if err != nil {
		return err
	}
	verdict := domain.JudgeFailures(recent)
	if verdict.Warn {
		if err := s.d.Notifier.Notify(ctx, domain.ConsecutiveFailureWarning(a.Email())); err != nil {
			return err
		}
	}
	if verdict.Lock {
		a.Lock(s.d.Now())
		if err := s.d.Accounts.Update(ctx, a); err != nil {
			return err
		}
		if err := s.d.Notifier.Notify(ctx, domain.AccountLocked(a.Email())); err != nil {
			return err
		}
	}
	return nil
}

// CreateUserInput は、管理者がユーザーを作るときの入力（未入力は nil）。
type CreateUserInput = domain.NewUserInput

// CreateUser は、管理者がユーザーを作り、パスワード設定の案内を送る。
//
// Python 版と同じく、メールアドレスが正しくなければ、ユーザー情報は確かめずにそのエラーだけを返す。
func (s *Service) CreateUser(ctx context.Context, actor Actor, in CreateUserInput) (*domain.Account, error) {
	if !actor.IsAdmin {
		return nil, ErrNotAllowedCreateUser
	}
	email, profile, err := domain.ValidateNewUser(in)
	if err != nil {
		return nil, err
	}
	// パスワードは、誰も知らない値のハッシュにしておく（案内のメールから設定するまでサインインできない）
	random, err := secret.RandomString(32)
	if err != nil {
		return nil, err
	}
	pw, err := domain.NewPassword(random)
	if err != nil {
		return nil, err
	}
	unusable, err := s.d.Hasher.Hash(pw)
	if err != nil {
		return nil, err
	}

	var a *domain.Account
	var code string
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		id, err := s.d.Accounts.NextID(ctx)
		if err != nil {
			return err
		}
		if a, err = domain.CreateByAdmin(id, email, unusable, profile); err != nil {
			return err
		}
		if err := s.d.Accounts.Create(ctx, a); err != nil {
			return err
		}
		code, err = s.issuePasswordToken(ctx, id, domain.PurposeNewUser)
		return err
	})
	if err != nil {
		return nil, err
	}
	link := domain.PasswordSetupLink(s.d.APHost, code)
	if err := s.d.Notifier.Notify(ctx, domain.NewUserCreated(email, link)); err != nil {
		return nil, err
	}
	return a, nil
}

// SendPasswordResetLink は、パスワード再設定のリンクをメールで送る。
func (s *Service) SendPasswordResetLink(ctx context.Context, email string) error {
	a, err := s.d.Accounts.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if a == nil {
		return ErrEmailNotRegistered
	}
	code, err := s.issuePasswordToken(ctx, a.ID(), domain.PurposeResetPassword)
	if err != nil {
		return err
	}
	link := domain.PasswordSetupLink(s.d.APHost, code)
	return s.d.Notifier.Notify(ctx, domain.PasswordResetRequested(a.Email(), link))
}

// ExchangeResetCode は、メールのリンクのコードを使い、新しいパスワードを設定するためのトークンと期限を返す。
// リンクのコードは一度しか使えない。
func (s *Service) ExchangeResetCode(ctx context.Context, rawCode string) (string, time.Time, error) {
	code, err := domain.NewTokenSecret(rawCode)
	if err != nil {
		return "", time.Time{}, ErrPasswordTokenNotFound
	}
	var next string
	var expiresAt time.Time
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.d.PasswordTokens.Find(ctx, code, domain.LinkPurposes()...)
		if err != nil {
			return err
		}
		if t == nil {
			return ErrPasswordTokenNotFound
		}
		if err := s.d.PasswordTokens.Delete(ctx, code); err != nil {
			return err
		}
		nt, err := domain.NewPasswordToken(t.AccountID(), domain.PurposeSetNewPassword, s.d.Now())
		if err != nil {
			return err
		}
		raw, err := secret.RandomString(64)
		if err != nil {
			return err
		}
		token, err := domain.NewTokenSecret(raw)
		if err != nil {
			return err
		}
		next, expiresAt = raw, nt.ExpiresAt()
		return s.d.PasswordTokens.Save(ctx, token, nt)
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return next, expiresAt, nil
}

// ResetPassword は、ExchangeResetCode のトークンでパスワードを設定する（ロックも解除される）。
func (s *Service) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	resetToken, err := domain.NewTokenSecret(rawToken)
	if err != nil {
		return ErrPasswordTokenNotFound
	}
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.d.PasswordTokens.Find(ctx, resetToken, domain.PurposeSetNewPassword)
		if err != nil {
			return err
		}
		if t == nil {
			return ErrPasswordTokenNotFound
		}
		a, err := s.d.Accounts.FindByID(ctx, t.AccountID())
		if err != nil {
			return err
		}
		if a == nil {
			return ErrPasswordTokenNotFound
		}
		if err := s.changePassword(ctx, a, &newPassword); err != nil {
			return err
		}
		return s.d.PasswordTokens.Delete(ctx, resetToken)
	})
}

// UpdatePassword は、今のパスワードを確かめてから、パスワードを変える。
func (s *Service) UpdatePassword(ctx context.Context, actor Actor, current, next *string) error {
	a, err := s.findActor(ctx, actor)
	if errors.Is(err, ErrAccountNotFound) || (err == nil && current == nil) {
		return ErrWrongCurrentPassword
	}
	if err != nil {
		return err
	}
	if ok, _, err := s.d.Hasher.Verify(a.PasswordHash(), *current); err != nil || !ok {
		return ErrWrongCurrentPassword
	}
	return s.changePassword(ctx, a, next)
}

// changePassword は、新しいパスワードを確かめて保存する。
func (s *Service) changePassword(ctx context.Context, a *domain.Account, plain *string) error {
	pw, err := domain.ValidateNewPassword(plain)
	if err != nil {
		return err
	}
	hash, err := s.d.Hasher.Hash(pw)
	if err != nil {
		return err
	}
	if err := a.ChangePassword(hash); err != nil {
		return err
	}
	return s.d.Accounts.Update(ctx, a)
}

// SendVerificationCode は、メールアドレス検証用のコードを作り直して送る。
func (s *Service) SendVerificationCode(ctx context.Context, actor Actor) error {
	a, err := s.findActor(ctx, actor)
	if err != nil {
		return err
	}
	raw, err := secret.RandomDigits(6)
	if err != nil {
		return err
	}
	code, err := domain.NewSixDigitCode(raw)
	if err != nil {
		return err
	}
	c, err := domain.NewVerificationCode(a.ID(), code, s.d.Now())
	if err != nil {
		return err
	}
	if err := s.d.Codes.Save(ctx, c); err != nil {
		return err
	}
	return s.d.Notifier.Notify(ctx, domain.VerificationCodeIssued(a.Email(), code))
}

// VerifyEmail は、コードでメールアドレスを検証する。間違えた回数が上限に達したら、コードを作り直して送る。
func (s *Service) VerifyEmail(ctx context.Context, actor Actor, input *string) error {
	a, err := s.findActor(ctx, actor)
	if err != nil {
		return err
	}
	c, err := s.d.Codes.Find(ctx, a.ID())
	if err != nil {
		return err
	}
	if c == nil {
		return ErrNoVerificationCode
	}
	switch c.Check(input, s.d.Now()) {
	case domain.CodeVerified:
		a.VerifyEmail()
		return s.d.Accounts.Update(ctx, a)
	case domain.CodeMismatch:
		if err := s.d.Codes.Save(ctx, c); err != nil {
			return err
		}
		return ErrVerificationCodeMismatch
	default:
		raw, err := secret.RandomDigits(6)
		if err != nil {
			return err
		}
		code, err := domain.NewSixDigitCode(raw)
		if err != nil {
			return err
		}
		c.Reissue(code, s.d.Now())
		if err := s.d.Codes.Save(ctx, c); err != nil {
			return err
		}
		if err := s.d.Notifier.Notify(ctx, domain.VerificationCodeIssued(a.Email(), code)); err != nil {
			return err
		}
		return ErrVerificationCodeReissued
	}
}

func (s *Service) findActor(ctx context.Context, actor Actor) (*domain.Account, error) {
	id, err := domain.NewID(actor.AccountID)
	if err != nil {
		return nil, ErrAccountNotFound
	}
	a, err := s.d.Accounts.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, ErrAccountNotFound
	}
	return a, nil
}

// issuePasswordToken は、パスワード設定用のトークンを保存し、メールのリンクに入れる値を返す。
func (s *Service) issuePasswordToken(ctx context.Context, id domain.ID, purpose domain.PasswordTokenPurpose) (string, error) {
	t, err := domain.NewPasswordToken(id, purpose, s.d.Now())
	if err != nil {
		return "", err
	}
	raw, err := secret.RandomString(64)
	if err != nil {
		return "", err
	}
	code, err := domain.NewTokenSecret(raw)
	if err != nil {
		return "", err
	}
	if err := s.d.PasswordTokens.Save(ctx, code, t); err != nil {
		return "", err
	}
	return code.String(), nil
}

// Account は、アカウントを返す（session コンテキストがトークンの中身を作るため）。なければ nil。
func (s *Service) Account(ctx context.Context, id int64) (*domain.Account, error) {
	accountID, err := domain.NewID(id)
	if err != nil {
		return nil, nil
	}
	return s.d.Accounts.FindByID(ctx, accountID)
}
