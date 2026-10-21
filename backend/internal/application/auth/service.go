// Package auth は、サインインやパスワード再設定など、認証の処理をまとめる。
//
// 動き（エラーコード、メールの文面、ロックの条件など）は Python 版と同じにする。
package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/IT-TEPPEN/auth/internal/apperr"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/mail"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/password"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/store"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/token"
)

// DefaultAudience は、このアプリ自身のトークンの aud。
const DefaultAudience = "authentication"

// パスワードの文字数（Python 版と同じ）
const (
	passwordMin = 8
	passwordMax = 50
)

// パスワード設定用のトークンの用途
const (
	purposeNewUser          = "new_user"
	purposeResetPassword    = "reset_password"
	purposeSetNewPassword   = "reset_password_update_new_password"
	resetTokenLifetime      = 10 * time.Minute
	newUserTokenLifetime    = 7 * 24 * time.Hour
	validationCodeLifetime  = 10 * time.Minute
	validationCodeMaxFailed = 3
)

// サインインの失敗の理由（sign_in_attempts.failure_reason、Python 版と同じ）
const (
	reasonEmailNotFound     = "email not found"
	reasonPasswordIncorrect = "incorrect password"
	reasonLocked            = "account locked"
)

// Service は認証の処理。
type Service struct {
	store   *store.Auth
	access  *token.Manager
	refresh *token.Manager
	mailer  mail.Sender
	apHost  string
	now     func() time.Time
}

// NewService は Service を作る。apHost はメール本文のリンクのホスト名（AP_HOST）。
func NewService(s *store.Auth, access, refresh *token.Manager, mailer mail.Sender, apHost string) *Service {
	return &Service{store: s, access: access, refresh: refresh, mailer: mailer, apHost: apHost, now: time.Now}
}

// Tokens は発行したトークン。
type Tokens struct {
	AccessToken  string
	RefreshToken string
	Access       token.Claims
}

// RequestInfo はリクエストの送り元。
type RequestInfo struct {
	IP        string
	UserAgent string
}

// SignUp はアカウントを作り、トークンを発行する。
func (s *Service) SignUp(ctx context.Context, email, plain *string) (*store.User, *Tokens, error) {
	var c apperr.Checker
	normalized := c.Email("email", email)
	c.String("password", plain, passwordMin, passwordMax)
	if err := c.Err(); err != nil {
		return nil, nil, err
	}
	hash, err := password.Hash(*plain)
	if err != nil {
		return nil, nil, err
	}
	id, err := s.store.CreateUser(ctx, normalized, hash, false)
	if errors.Is(err, store.ErrDuplicateEmail) {
		return nil, nil, apperr.DuplicatedEmail
	}
	if err != nil {
		return nil, nil, err
	}
	// Python 版と同じく、サインアップも成功した試行として記録する（送り元は記録しない）
	if err := s.store.RecordSignInAttempt(ctx, store.SignInAttempt{Email: normalized, Succeeded: true}); err != nil {
		return nil, nil, err
	}
	tokens, err := s.IssueTokens(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return &store.User{ID: id, Email: normalized}, tokens, nil
}

// SignIn は、メールアドレスとパスワードを確かめ、トークンを発行する。
//
// 3 回続けて間違えると警告のメールを、5 回続けて間違えるとアカウントをロックしてメールを送る。
func (s *Service) SignIn(ctx context.Context, email, plain string, info RequestInfo) (*Tokens, error) {
	record := func(ok bool, reason string) error {
		return s.store.RecordSignInAttempt(ctx, store.SignInAttempt{
			Email: email, Succeeded: ok, FailureReason: reason, IP: info.IP, UserAgent: info.UserAgent,
		})
	}

	u, err := s.store.FindUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if u == nil {
		if err := record(false, reasonEmailNotFound); err != nil {
			return nil, err
		}
		return nil, apperr.FailedToSignIn
	}
	if u.IsLocked {
		if err := record(false, reasonLocked); err != nil {
			return nil, err
		}
		return nil, apperr.FailedToSignIn
	}
	ok, rehash, err := password.Verify(u.PasswordHash, plain)
	if err != nil {
		return nil, err
	}
	if !ok {
		if err := record(false, reasonPasswordIncorrect); err != nil {
			return nil, err
		}
		if err := s.checkConsecutiveFailures(ctx, u); err != nil {
			return nil, err
		}
		return nil, apperr.FailedToSignIn
	}
	if err := record(true, ""); err != nil {
		return nil, err
	}
	// Python 版から移したパスワードは、新しい方式で保存し直す
	if rehash {
		if hash, err := password.Hash(plain); err == nil {
			if err := s.store.UpdatePassword(ctx, u.ID, hash, false); err != nil {
				return nil, err
			}
		}
	}
	return s.IssueTokens(ctx, u.ID)
}

func (s *Service) checkConsecutiveFailures(ctx context.Context, u *store.User) error {
	results, err := s.store.RecentSignInResults(ctx, u.Email, 5)
	if err != nil {
		return err
	}
	failedFirst := func(n int) bool {
		if len(results) < n {
			return false
		}
		for _, ok := range results[:n] {
			if ok {
				return false
			}
		}
		return true
	}
	// ちょうど 3 回目の失敗で 1 度だけ警告する
	if failedFirst(3) && (len(results) == 3 || results[3]) {
		if err := s.send(ctx, u.Email, "3回連続でログインに失敗しました",
			"あなたのユーザーで3回連続でログインに失敗しました。\n"+
				"5回連続でログインに失敗しいた場合、アカウントがロックされます。\n"+
				"パスワードを忘れた場合は、パスワード再設定を行ってください。"); err != nil {
			return err
		}
	}
	if failedFirst(5) {
		if err := s.store.Lock(ctx, u.ID); err != nil {
			return err
		}
		if err := s.send(ctx, u.Email, "アカウントがロックされました",
			"あなたのユーザーで5回連続でログインに失敗しました。\n"+
				"アカウントがロックされました。\n"+
				"パスワードを忘れた場合は、パスワード再設定によってアカウントロックの解除が可能です。"); err != nil {
			return err
		}
	}
	return nil
}

// IssueTokens は、このアプリ用のアクセストークンとリフレッシュトークンを発行する。
func (s *Service) IssueTokens(ctx context.Context, userID int64) (*Tokens, error) {
	claims, err := s.accessClaims(ctx, userID, DefaultAudience)
	if err != nil {
		return nil, err
	}
	accessToken, err := s.access.Encode(ctx, claims)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.newRefreshToken(ctx, userID, DefaultAudience)
	if err != nil {
		return nil, err
	}
	decoded, err := s.access.Decode(ctx, accessToken, token.DecodeOptions{Audience: DefaultAudience})
	if err != nil {
		return nil, err
	}
	return &Tokens{AccessToken: accessToken, RefreshToken: refreshToken, Access: decoded}, nil
}

func (s *Service) newRefreshToken(ctx context.Context, userID int64, audience string) (string, error) {
	key, err := randomString(32)
	if err != nil {
		return "", err
	}
	if err := s.store.SaveRefreshSession(ctx, userID, key, audience, s.now().Add(s.refresh.Lifetime())); err != nil {
		return "", err
	}
	return s.refresh.Encode(ctx, token.Claims{"id": userID, "key": key})
}

// accessClaims は、アクセストークンの中身を作る（Python 版と同じ項目）。
// ユーザー情報が未登録なら、氏名や組織などの項目を入れない。
func (s *Service) accessClaims(ctx context.Context, userID int64, audience string) (token.Claims, error) {
	sub, err := s.store.TokenSubject(ctx, userID)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, apperr.NotFoundRefreshToken
	}
	c := token.Claims{
		"id":          sub.ID,
		"email":       sub.Email,
		"validated":   sub.Validated,
		"aud":         audience,
		"initialized": sub.HasProfile,
	}
	if sub.HasProfile {
		c["employee_num"] = sub.EmployeeNum
		c["last_name"] = sub.LastName
		c["first_name"] = sub.FirstName
		c["name"] = sub.LastName + " " + sub.FirstName
		c["phs_number"] = sub.PhsNumber
		c["is_admin"] = sub.IsAdmin
		c["organization_id"] = sub.OrgID
		c["organization_name"] = sub.OrgName
		c["organization_full_name"] = sub.OrgFullName
	}
	return c, nil
}

// ValidateAccessToken は、アクセストークンを確かめて中身を返す。
func (s *Service) ValidateAccessToken(ctx context.Context, raw, audience string) (token.Claims, error) {
	if audience == "" {
		audience = DefaultAudience
	}
	claims, err := s.access.Decode(ctx, raw, token.DecodeOptions{Audience: audience})
	switch {
	case err == nil:
		return claims, nil
	case errors.Is(err, token.ErrNoToken):
		return nil, apperr.NoToken
	case errors.Is(err, token.ErrExpired):
		return nil, apperr.ExpiredAccessToken
	case errors.Is(err, token.ErrInvalid), errors.Is(err, token.ErrInvalidAudience), errors.Is(err, token.ErrUnknownKey):
		return nil, apperr.InvalidAccessToken
	default:
		return nil, err
	}
}

// Refresh は、リフレッシュトークンから新しいトークンを発行する。
//
// Python 版と同じく、使ったリフレッシュトークンは期限まで有効なままにする
// （同時に届いた複数のリクエストが、それぞれリフレッシュしても失敗しないように）。
func (s *Service) Refresh(ctx context.Context, raw string) (*Tokens, error) {
	claims, err := s.refresh.Decode(ctx, raw, token.DecodeOptions{})
	if err != nil {
		return nil, apperr.RefreshTokenError
	}
	userID, okID := int64Claim(claims, "id")
	key, okKey := claims["key"].(string)
	if !okID || !okKey {
		return nil, apperr.RefreshTokenError
	}
	exists, err := s.store.RefreshSessionExists(ctx, userID, key, DefaultAudience)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperr.NotFoundRefreshToken
	}
	return s.IssueTokens(ctx, userID)
}

// SignOut は、リフレッシュトークンを無効にする。
func (s *Service) SignOut(ctx context.Context, raw string) error {
	if raw == "" {
		return apperr.NoToken
	}
	claims, err := token.DecodeUnverified(raw)
	if err != nil {
		return nil // 無効にするものがない
	}
	userID, okID := int64Claim(claims, "id")
	key, okKey := claims["key"].(string)
	if !okID || !okKey {
		return nil
	}
	return s.store.DeleteRefreshSession(ctx, userID, key, DefaultAudience)
}

// CreateUserInput は、管理者がユーザーを作るときの入力。
type CreateUserInput struct {
	Email       *string
	EmployeeNum *string
	LastName    *string
	FirstName   *string
	PhsNumber   *string
}

// CreateUser は、管理者がユーザーを作り、パスワード設定用のメールを送る。
func (s *Service) CreateUser(ctx context.Context, actor token.Claims, in CreateUserInput) (*store.User, error) {
	if admin, _ := actor["is_admin"].(bool); !admin {
		return nil, apperr.NotAllowedCreateUser
	}
	var ec apperr.Checker
	email := ec.Email("email", in.Email)
	if err := ec.Err(); err != nil {
		return nil, err
	}
	var pc apperr.Checker
	pc.String("employee_num", in.EmployeeNum, 1, 11)
	pc.String("last_name", in.LastName, 1, 50)
	pc.String("first_name", in.FirstName, 1, 50)
	pc.OptionalString("phs_number", in.PhsNumber, 4, 4)
	if err := pc.Err(); err != nil {
		return nil, err
	}

	// パスワードは、メールのリンクから設定するまで使えない値にしておく
	unusable, err := randomString(32)
	if err != nil {
		return nil, err
	}
	hash, err := password.Hash(unusable)
	if err != nil {
		return nil, err
	}
	id, err := s.store.CreateUserWithProfile(ctx, email, hash, true, store.Profile{
		EmployeeNum: *in.EmployeeNum, LastName: *in.LastName, FirstName: *in.FirstName, PhsNumber: in.PhsNumber,
	})
	switch {
	case errors.Is(err, store.ErrDuplicateEmail):
		return nil, apperr.DuplicatedEmail
	case errors.Is(err, store.ErrDuplicateEmployeeNum):
		return nil, apperr.DuplicatedEmployeeNum
	case err != nil:
		return nil, err
	}

	code, err := s.newPasswordToken(ctx, id, purposeNewUser, newUserTokenLifetime)
	if err != nil {
		return nil, err
	}
	if err := s.send(ctx, email, "ユーザー作成のお知らせ",
		"あなたのメールアドレスで新規ユーザーが作成されました。\n"+
			"以下のリセットパスワードページでパスワードを設定してください。\n\n"+
			"リンク: "+s.passwordLink(code)+"\n"+
			"※リンクの有効期限は7日間です。"); err != nil {
		return nil, err
	}
	return &store.User{ID: id, Email: email, EmailVerified: true}, nil
}

// SendPasswordResetLink は、パスワード再設定用のリンクをメールで送る。
func (s *Service) SendPasswordResetLink(ctx context.Context, email string) error {
	u, err := s.store.FindUserByEmail(ctx, email)
	if err != nil {
		return err
	}
	if u == nil {
		return apperr.NotFoundEmail
	}
	code, err := s.newPasswordToken(ctx, u.ID, purposeResetPassword, resetTokenLifetime)
	if err != nil {
		return err
	}
	return s.send(ctx, email, "パスワード再設定",
		"パスワード再設定のリクエストがありました。\n"+
			"以下のリンクからパスワードを再設定してください。\n\n"+
			"リンク: "+s.passwordLink(code)+"\n"+
			"※リンクの有効期限は10分です。")
}

// ExchangeResetCode は、メールのリンクのコードを確かめ、パスワードを設定するためのトークンを返す。
func (s *Service) ExchangeResetCode(ctx context.Context, code string) (string, time.Time, error) {
	oldHash := password.HashToken(code)
	userID, err := s.store.FindPasswordToken(ctx, oldHash, []string{purposeResetPassword, purposeNewUser})
	if err != nil {
		return "", time.Time{}, err
	}
	if userID == 0 {
		return "", time.Time{}, apperr.NotFoundPasswordToken
	}
	next, err := randomString(64)
	if err != nil {
		return "", time.Time{}, err
	}
	expiresAt := s.now().Add(resetTokenLifetime)
	if err := s.store.ExchangePasswordToken(ctx, oldHash, password.HashToken(next), userID, purposeSetNewPassword, expiresAt); err != nil {
		return "", time.Time{}, err
	}
	return next, expiresAt, nil
}

// ResetPassword は、ExchangeResetCode のトークンで、パスワードを設定する（ロックも解除する）。
func (s *Service) ResetPassword(ctx context.Context, resetToken string, plain *string) error {
	tokenHash := password.HashToken(resetToken)
	userID, err := s.store.FindPasswordToken(ctx, tokenHash, []string{purposeSetNewPassword})
	if err != nil {
		return err
	}
	if userID == 0 {
		return apperr.NotFoundPasswordToken
	}
	var c apperr.Checker
	c.String("password", plain, passwordMin, passwordMax)
	if err := c.Err(); err != nil {
		return err
	}
	hash, err := password.Hash(*plain)
	if err != nil {
		return err
	}
	return s.store.ResetPassword(ctx, userID, hash, tokenHash)
}

// UpdatePassword は、今のパスワードを確かめてから、パスワードを変える。
func (s *Service) UpdatePassword(ctx context.Context, actor token.Claims, current, next *string) error {
	userID, _ := int64Claim(actor, "id")
	u, err := s.store.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if u == nil {
		return apperr.NotFoundEmail
	}
	if current == nil {
		return apperr.InvalidPassword
	}
	if ok, _, err := password.Verify(u.PasswordHash, *current); err != nil || !ok {
		return apperr.InvalidPassword
	}
	var c apperr.Checker
	c.String("password", next, passwordMin, passwordMax)
	if err := c.Err(); err != nil {
		return err
	}
	hash, err := password.Hash(*next)
	if err != nil {
		return err
	}
	return s.store.UpdatePassword(ctx, u.ID, hash, true)
}

// SendValidationCode は、メールアドレス検証用の 6 桁のコードを送る。
func (s *Service) SendValidationCode(ctx context.Context, actor token.Claims) error {
	userID, _ := int64Claim(actor, "id")
	email, _ := actor["email"].(string)
	v, err := s.newValidationCode(userID)
	if err != nil {
		return err
	}
	if err := s.store.SaveValidationCode(ctx, v); err != nil {
		return err
	}
	return s.sendValidationCode(ctx, email, v.Code)
}

// VerifyEmail は、コードでメールアドレスを検証する。
// 3 回間違えると、コードを作り直してメールで送る。
func (s *Service) VerifyEmail(ctx context.Context, actor token.Claims, code *string) error {
	userID, _ := int64Claim(actor, "id")
	email, _ := actor["email"].(string)
	v, err := s.store.FindValidationCode(ctx, userID)
	if err != nil {
		return err
	}
	if v == nil {
		return apperr.NoValidationCode
	}
	if code != nil && *code == v.Code && s.now().Before(v.ExpiresAt) {
		return s.store.SetEmailVerified(ctx, userID)
	}
	v.FailedCount++
	if v.FailedCount < validationCodeMaxFailed {
		if err := s.store.SaveValidationCode(ctx, *v); err != nil {
			return err
		}
		return apperr.FailedToValidateCode
	}
	next, err := s.newValidationCode(userID)
	if err != nil {
		return err
	}
	if err := s.store.SaveValidationCode(ctx, next); err != nil {
		return err
	}
	if err := s.sendValidationCode(ctx, email, next.Code); err != nil {
		return err
	}
	return apperr.ValidationCodeReissued
}

func (s *Service) newValidationCode(userID int64) (store.ValidationCode, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return store.ValidationCode{}, err
	}
	return store.ValidationCode{
		UserID: userID, Code: fmt.Sprintf("%06d", n.Int64()), ExpiresAt: s.now().Add(validationCodeLifetime),
	}, nil
}

func (s *Service) sendValidationCode(ctx context.Context, email, code string) error {
	return s.send(ctx, email, "メールアドレスの検証用コードの通知",
		"あなたのメールアドレスで新規ユーザが作成されました。\n"+
			"メールアドレスの検証が必要なため、サイトで以下の6桁のコードを入力してください。\n\n"+
			"コード: ["+code+"]\n"+
			"有効期限は10分間です。")
}

func (s *Service) newPasswordToken(ctx context.Context, userID int64, purpose string, lifetime time.Duration) (string, error) {
	code, err := randomString(64)
	if err != nil {
		return "", err
	}
	if err := s.store.SavePasswordToken(ctx, password.HashToken(code), userID, purpose, s.now().Add(lifetime)); err != nil {
		return "", err
	}
	return code, nil
}

// passwordLink は、パスワード設定ページのリンク（綴りも Python 版と同じ）。
func (s *Service) passwordLink(code string) string {
	return "http://" + s.apHost + "/vaildate-password-reset-code?code=" + code
}

func (s *Service) send(ctx context.Context, to, subject, body string) error {
	return s.mailer.Send(ctx, mail.Message{To: to, Subject: subject, Body: body})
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

// int64Claim は、トークンの数値の項目を読む。
func int64Claim(c token.Claims, key string) (int64, bool) {
	switch v := c[key].(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}

// Int64Claim は int64Claim を外から使えるようにしたもの。
func Int64Claim(c token.Claims, key string) (int64, bool) { return int64Claim(c, key) }
