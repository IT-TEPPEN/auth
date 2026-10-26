// Package auth は、認証のユースケース（サインイン、パスワード再設定など）をまとめる。
//
// 業務のルール（値の決まり、ロックの条件、トークンの中身など）はドメイン層（domain/account、domain/session）にあり、
// ここでは、それらを組み合わせて、保存やメール送信、トランザクションを扱う。
package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/IT-TEPPEN/auth/internal/domain/account"
	"github.com/IT-TEPPEN/auth/internal/domain/session"
)

// Transactor は、複数の保存を 1 つのトランザクションにまとめる。
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Locker は、トランザクションの間、名前つきの排他ロックを取る。
type Locker interface {
	Lock(ctx context.Context, name string) error
}

// Deps は Service が使うもの。
type Deps struct {
	Tx             Transactor
	Locker         Locker
	Accounts       account.Repository
	Attempts       account.SignInAttempts
	PasswordTokens account.PasswordTokens
	Codes          account.VerificationCodes
	Sessions       session.Repository
	Subjects       session.Subjects
	Hasher         account.PasswordHasher
	Notifier       account.Notifier
	AccessTokens   session.TokenCodec
	RefreshTokens  session.TokenCodec
	// APHost は、メール本文のリンクのホスト名（AP_HOST）。
	APHost string
	// Now は今の時刻（テストで差し替える）。nil なら time.Now。
	Now func() time.Time
}

// Service は認証のユースケース。
type Service struct{ d Deps }

// NewService は Service を作る。
func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{d: d}
}

// Actor は、アクセストークンで確かめた、操作する人。
type Actor struct {
	AccountID account.ID
	Email     string
	IsAdmin   bool
	// Claims はアクセストークンの中身（サインイン状態の応答に使う）。
	Claims map[string]any
}

func actorFrom(claims map[string]any) *Actor {
	id, _ := session.Int64Claim(claims, "id")
	email, _ := claims["email"].(string)
	admin, _ := claims["is_admin"].(bool)
	return &Actor{AccountID: account.ID(id), Email: email, IsAdmin: admin, Claims: claims}
}

// Tokens は発行したトークン。
type Tokens struct {
	AccessToken  string
	RefreshToken string
	Actor        *Actor
}

// RequestInfo はリクエストの送り元。
type RequestInfo struct {
	IP        string
	UserAgent string
}

// SignUp は、自分でアカウントを作り、トークンを発行する。
func (s *Service) SignUp(ctx context.Context, emailIn, passwordIn string) (*account.Account, *Tokens, error) {
	var v account.Violations
	email, err := account.NewEmail(emailIn)
	v.Add("email", err)
	pw, err := account.NewPassword(passwordIn)
	v.Add("password", err)
	if err := v.Err(); err != nil {
		return nil, nil, err
	}
	hash, err := s.d.Hasher.Hash(pw)
	if err != nil {
		return nil, nil, err
	}
	a := account.SignUp(email, hash)
	if err := s.d.Accounts.Create(ctx, a); err != nil {
		return nil, nil, err
	}
	// Python 版と同じく、サインアップも成功した試行として記録する（送り元は記録しない）
	if err := s.d.Attempts.Record(ctx, account.SignInAttempt{Email: email.String(), Succeeded: true}); err != nil {
		return nil, nil, err
	}
	tokens, err := s.IssueTokens(ctx, a.ID)
	return a, tokens, err
}

// SignIn は、メールアドレスとパスワードを確かめ、トークンを発行する。
func (s *Service) SignIn(ctx context.Context, email, plain string, info RequestInfo) (*Tokens, error) {
	attempt := account.SignInAttempt{Email: email, IP: info.IP, UserAgent: info.UserAgent}
	fail := func(reason string) error {
		attempt.FailureReason = reason
		if err := s.d.Attempts.Record(ctx, attempt); err != nil {
			return err
		}
		return ErrSignInFailed
	}

	a, err := s.d.Accounts.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, fail(account.FailureEmailNotFound)
	}
	if !a.CanSignIn() {
		return nil, fail(account.FailureLocked)
	}
	ok, rehash, err := s.d.Hasher.Verify(a.PasswordHash, plain)
	if err != nil {
		return nil, err
	}
	if !ok {
		if err := fail(account.FailurePasswordIncorrect); !errors.Is(err, ErrSignInFailed) {
			return nil, err
		}
		if err := s.handleConsecutiveFailures(ctx, a); err != nil {
			return nil, err
		}
		return nil, ErrSignInFailed
	}

	attempt.Succeeded = true
	if err := s.d.Attempts.Record(ctx, attempt); err != nil {
		return nil, err
	}
	// Python 版から移したパスワードは、新しい方式で保存し直す
	if rehash {
		if pw, err := account.NewPassword(plain); err == nil {
			if hash, err := s.d.Hasher.Hash(pw); err == nil {
				a.Rehash(hash)
				if err := s.d.Accounts.Update(ctx, a); err != nil {
					return nil, err
				}
			}
		}
	}
	return s.IssueTokens(ctx, a.ID)
}

func (s *Service) handleConsecutiveFailures(ctx context.Context, a *account.Account) error {
	recent, err := s.d.Attempts.RecentResults(ctx, a.Email.String(), account.LockAfterFailures)
	if err != nil {
		return err
	}
	verdict := account.JudgeFailures(recent)
	if verdict.Warn {
		if err := s.d.Notifier.Notify(ctx, account.ConsecutiveFailureWarning(a.Email)); err != nil {
			return err
		}
	}
	if verdict.Lock {
		a.Lock(s.d.Now())
		if err := s.d.Accounts.Update(ctx, a); err != nil {
			return err
		}
		if err := s.d.Notifier.Notify(ctx, account.AccountLocked(a.Email)); err != nil {
			return err
		}
	}
	return nil
}

// IssueTokens は、このアプリ用のアクセストークンとリフレッシュトークンを発行する。
func (s *Service) IssueTokens(ctx context.Context, id account.ID) (*Tokens, error) {
	subject, err := s.d.Subjects.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	if subject == nil {
		return nil, ErrRefreshSessionNotFound
	}
	access, err := s.d.AccessTokens.Encode(ctx, session.AccessClaims(subject, session.DefaultAudience))
	if err != nil {
		return nil, err
	}
	key, err := randomString(32)
	if err != nil {
		return nil, err
	}
	rs := session.RefreshSession{
		AccountID: id, Key: key, Audience: session.DefaultAudience,
		ExpiresAt: s.d.Now().Add(s.d.RefreshTokens.Lifetime()),
	}
	if err := s.d.Sessions.Save(ctx, rs); err != nil {
		return nil, err
	}
	refresh, err := s.d.RefreshTokens.Encode(ctx, session.RefreshClaims(rs))
	if err != nil {
		return nil, err
	}
	claims, err := s.d.AccessTokens.Decode(ctx, access, session.DefaultAudience)
	if err != nil {
		return nil, err
	}
	return &Tokens{AccessToken: access, RefreshToken: refresh, Actor: actorFrom(claims)}, nil
}

// Authenticate は、アクセストークンを確かめて、操作する人を返す。audience が空ならこのアプリ用として確かめる。
func (s *Service) Authenticate(ctx context.Context, raw, audience string) (*Actor, error) {
	if audience == "" {
		audience = session.DefaultAudience
	}
	claims, err := s.d.AccessTokens.Decode(ctx, raw, audience)
	switch {
	case err == nil:
		return actorFrom(claims), nil
	case errors.Is(err, session.ErrTokenMissing):
		return nil, ErrNotSignedIn
	case errors.Is(err, session.ErrTokenExpired):
		return nil, ErrAccessTokenExpired
	case errors.Is(err, session.ErrTokenInvalid), errors.Is(err, session.ErrTokenAudience):
		return nil, ErrInvalidAccessToken
	default:
		return nil, err
	}
}

// Refresh は、リフレッシュトークンから新しいトークンを発行する。
//
// Python 版と同じく、使ったリフレッシュトークンは期限まで有効なままにする
// （同時に届いた複数のリクエストが、それぞれリフレッシュしても失敗しないように）。
func (s *Service) Refresh(ctx context.Context, raw string) (*Tokens, error) {
	claims, err := s.d.RefreshTokens.Decode(ctx, raw, "")
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	id, key, ok := session.ParseRefreshClaims(claims)
	if !ok {
		return nil, ErrInvalidRefreshToken
	}
	exists, err := s.d.Sessions.Exists(ctx, account.ID(id), key, session.DefaultAudience)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrRefreshSessionNotFound
	}
	return s.IssueTokens(ctx, account.ID(id))
}

// SignOut は、リフレッシュトークンのセッションを無効にする。
func (s *Service) SignOut(ctx context.Context, raw string) error {
	if raw == "" {
		return ErrNotSignedIn
	}
	claims, err := s.d.RefreshTokens.Peek(raw)
	if err != nil {
		return nil // 無効にするものがない
	}
	id, key, ok := session.ParseRefreshClaims(claims)
	if !ok {
		return nil
	}
	return s.d.Sessions.Delete(ctx, account.ID(id), key, session.DefaultAudience)
}

// CreateUserInput は、管理者がユーザーを作るときの入力（未入力は nil）。
type CreateUserInput struct {
	Email *string
	account.ProfileInput
}

// CreateUser は、管理者がユーザーを作り、パスワード設定の案内を送る。
//
// Python 版と同じく、メールアドレスが正しくなければ、ユーザー情報は確かめずにそのエラーだけを返す。
func (s *Service) CreateUser(ctx context.Context, actor *Actor, in CreateUserInput) (*account.Account, error) {
	if !actor.IsAdmin {
		return nil, ErrNotAllowedCreateUser
	}
	var v account.Violations
	var email account.Email
	if in.Email == nil {
		v.Missing("email")
	} else {
		var err error
		email, err = account.NewEmail(*in.Email)
		v.Add("email", err)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	profile, err := account.NewProfile(in.ProfileInput)
	if err != nil {
		return nil, err
	}
	unusable, err := s.unusablePassword()
	if err != nil {
		return nil, err
	}

	a := account.CreateByAdmin(email, unusable, profile)
	var code string
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Accounts.Create(ctx, a); err != nil {
			return err
		}
		code, err = s.issuePasswordToken(ctx, a.ID, account.PurposeNewUser)
		return err
	})
	if err != nil {
		return nil, err
	}
	link := account.PasswordSetupLink(s.d.APHost, code)
	if err := s.d.Notifier.Notify(ctx, account.NewUserCreated(email, link)); err != nil {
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
	code, err := s.issuePasswordToken(ctx, a.ID, account.PurposeResetPassword)
	if err != nil {
		return err
	}
	link := account.PasswordSetupLink(s.d.APHost, code)
	return s.d.Notifier.Notify(ctx, account.PasswordResetRequested(a.Email, link))
}

// ExchangeResetCode は、メールのリンクのコードを使い、新しいパスワードを設定するためのトークンと期限を返す。
// リンクのコードは一度しか使えない。
func (s *Service) ExchangeResetCode(ctx context.Context, code string) (string, time.Time, error) {
	var next string
	var expiresAt time.Time
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.d.PasswordTokens.Find(ctx, code, account.LinkPurposes...)
		if err != nil {
			return err
		}
		if t == nil {
			return ErrPasswordTokenNotFound
		}
		if err := s.d.PasswordTokens.Delete(ctx, code); err != nil {
			return err
		}
		if next, err = randomString(64); err != nil {
			return err
		}
		nt := account.NewPasswordToken(t.AccountID, account.PurposeSetNewPassword, s.d.Now())
		expiresAt = nt.ExpiresAt
		return s.d.PasswordTokens.Save(ctx, next, nt)
	})
	return next, expiresAt, err
}

// ResetPassword は、ExchangeResetCode のトークンでパスワードを設定する（ロックも解除される）。
func (s *Service) ResetPassword(ctx context.Context, resetToken, newPassword string) error {
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.d.PasswordTokens.Find(ctx, resetToken, account.PurposeSetNewPassword)
		if err != nil {
			return err
		}
		if t == nil {
			return ErrPasswordTokenNotFound
		}
		a, err := s.d.Accounts.FindByID(ctx, t.AccountID)
		if err != nil {
			return err
		}
		if a == nil {
			return ErrPasswordTokenNotFound
		}
		if err := s.changePassword(ctx, a, newPassword); err != nil {
			return err
		}
		return s.d.PasswordTokens.Delete(ctx, resetToken)
	})
}

// UpdatePassword は、今のパスワードを確かめてから、パスワードを変える。
func (s *Service) UpdatePassword(ctx context.Context, actor *Actor, current, next *string) error {
	a, err := s.d.Accounts.FindByID(ctx, actor.AccountID)
	if err != nil {
		return err
	}
	if a == nil || current == nil {
		return ErrWrongCurrentPassword
	}
	if ok, _, err := s.d.Hasher.Verify(a.PasswordHash, *current); err != nil || !ok {
		return ErrWrongCurrentPassword
	}
	if next == nil {
		var v account.Violations
		v.Missing("password")
		return v.Err()
	}
	return s.changePassword(ctx, a, *next)
}

// changePassword は、新しいパスワードを確かめて保存する。エラーの項目名は Python 版と同じく password。
func (s *Service) changePassword(ctx context.Context, a *account.Account, plain string) error {
	pw, err := account.NewPassword(plain)
	if err != nil {
		var v account.Violations
		v.Add("password", err)
		return v.Err()
	}
	hash, err := s.d.Hasher.Hash(pw)
	if err != nil {
		return err
	}
	a.ChangePassword(hash)
	return s.d.Accounts.Update(ctx, a)
}

// SendVerificationCode は、メールアドレス検証用のコードを作り直して送る。
func (s *Service) SendVerificationCode(ctx context.Context, actor *Actor) error {
	code, err := randomDigits(6)
	if err != nil {
		return err
	}
	c := account.NewVerificationCode(actor.AccountID, code, s.d.Now())
	if err := s.d.Codes.Save(ctx, c); err != nil {
		return err
	}
	return s.d.Notifier.Notify(ctx, account.VerificationCodeIssued(account.EmailFromTrusted(actor.Email), code))
}

// VerifyEmail は、コードでメールアドレスを検証する。間違えた回数が上限に達したら、コードを作り直して送る。
func (s *Service) VerifyEmail(ctx context.Context, actor *Actor, input *string) error {
	c, err := s.d.Codes.Find(ctx, actor.AccountID)
	if err != nil {
		return err
	}
	if c == nil {
		return ErrNoVerificationCode
	}
	switch c.Check(input, s.d.Now()) {
	case account.CodeVerified:
		a, err := s.d.Accounts.FindByID(ctx, actor.AccountID)
		if err != nil || a == nil {
			return err
		}
		a.VerifyEmail()
		return s.d.Accounts.Update(ctx, a)
	case account.CodeMismatch:
		if err := s.d.Codes.Save(ctx, c); err != nil {
			return err
		}
		return ErrVerificationCodeMismatch
	default:
		code, err := randomDigits(6)
		if err != nil {
			return err
		}
		c.Reissue(code, s.d.Now())
		if err := s.d.Codes.Save(ctx, c); err != nil {
			return err
		}
		if err := s.d.Notifier.Notify(ctx, account.VerificationCodeIssued(account.EmailFromTrusted(actor.Email), code)); err != nil {
			return err
		}
		return ErrVerificationCodeReissued
	}
}

func (s *Service) issuePasswordToken(ctx context.Context, id account.ID, purpose account.PasswordTokenPurpose) (string, error) {
	code, err := randomString(64)
	if err != nil {
		return "", err
	}
	if err := s.d.PasswordTokens.Save(ctx, code, account.NewPasswordToken(id, purpose, s.d.Now())); err != nil {
		return "", err
	}
	return code, nil
}

// unusablePassword は、誰も知らないパスワードのハッシュ（パスワードを設定するまでサインインできない）。
func (s *Service) unusablePassword() (account.PasswordHash, error) {
	secret, err := randomString(32)
	if err != nil {
		return "", err
	}
	pw, err := account.NewPassword(secret)
	if err != nil {
		return "", err
	}
	return s.d.Hasher.Hash(pw)
}

const randomAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// randomString は、英数字のランダムな文字列を作る（暗号用の乱数を使う）。
func randomString(n int) (string, error) {
	b := make([]byte, n)
	max := big.NewInt(int64(len(randomAlphabet)))
	for i := range b {
		r, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = randomAlphabet[r.Int64()]
	}
	return string(b), nil
}

// randomDigits は、n 桁の数字の文字列を作る。
func randomDigits(n int) (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	r, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", n, r.Int64()), nil
}
