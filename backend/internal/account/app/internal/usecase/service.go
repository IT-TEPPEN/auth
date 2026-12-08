// Package usecase combines domain rules with persistence, notifications and transactions.
// Issuing tokens belongs to the session context. It may import only domain, port and the platform packages ADR-007 allows (secret, derrors, audit).
package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

type Deps struct {
	Tx             port.Transactor
	Locker         port.Locker
	Accounts       domain.Repository
	Attempts       domain.SignInAttempts
	PasswordTokens domain.PasswordTokens
	Codes          domain.VerificationCodes
	Hasher         port.PasswordHasher
	Notifier       port.Notifier
	Audit          port.AuditLog
	Organizations  port.OrganizationDirectory
	Sessions       port.SessionRevoker
	SystemUsers    port.SystemUsers
	// AdminEmail (APP_ADMIN_EMAIL) is left out of user lists, as in the Python version.
	AdminEmail string
	// APHost is the host used in email links (AP_HOST).
	APHost string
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

type Origin struct {
	IP        string
	UserAgent string
}

func (s *Service) SignUp(ctx context.Context, emailIn, passwordIn string) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.Service.SignUp")
	email, pw, err := domain.ValidateSignUp(emailIn, passwordIn)
	if err != nil {
		return nil, err
	}
	hash, err := s.d.Hasher.Hash(ctx, pw)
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
		// The Python version records a sign-up as a successful attempt, without the origin.
		if err := s.d.Attempts.Record(ctx, domain.SucceededAttempt(email.String(), domain.NewOrigin("", ""))); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.AnonymousActor, Action: actionCreate, Target: userTarget(a), Result: audit.Success,
			Details: map[string]any{"after": accountFields(a)},
		})
	})
	if err != nil {
		return nil, err
	}
	return a, nil
}

// SignIn sends a warning after 3 failures in a row and locks the account after 5.
func (s *Service) SignIn(ctx context.Context, email, plain string, from Origin) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.Service.SignIn")
	origin := domain.NewOrigin(from.IP, from.UserAgent)
	// A failure is recorded outside a transaction: the attempt counts toward the lock.
	fail := func(a *domain.Account, reason domain.FailureReason) error {
		if err := s.d.Attempts.Record(ctx, domain.FailedAttempt(email, reason, origin)); err != nil {
			return err
		}
		e := audit.Event{
			Actor: audit.AnonymousActor, Action: actionSignIn, Result: audit.Failure,
			Reason: failureCode(reason), Details: map[string]any{"email": email},
		}
		if a != nil {
			e.Target = userTarget(a)
		}
		if err := s.d.Audit.Record(ctx, e); err != nil {
			return err
		}
		return ErrSignInFailed
	}

	a, err := s.d.Accounts.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, fail(nil, domain.FailureEmailNotFound)
	}
	if !a.IsActive() {
		return nil, fail(a, domain.FailureDeactivated)
	}
	if !a.CanSignIn() {
		return nil, fail(a, domain.FailureLocked)
	}
	ok, rehash, err := s.d.Hasher.Verify(ctx, a.PasswordHash(), plain)
	if err != nil {
		return nil, err
	}
	if !ok {
		if err := fail(a, domain.FailurePasswordIncorrect); !errors.Is(err, ErrSignInFailed) {
			return nil, err
		}
		if err := s.handleConsecutiveFailures(ctx, a); err != nil {
			return nil, err
		}
		return nil, ErrSignInFailed
	}

	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Attempts.Record(ctx, domain.SucceededAttempt(email, origin)); err != nil {
			return err
		}
		// Passwords migrated from the Python version are rehashed with the current scheme.
		if rehash {
			if pw, err := domain.NewPassword(plain); err == nil {
				if hash, err := s.d.Hasher.Hash(ctx, pw); err == nil && a.Rehash(hash) == nil {
					if err := s.d.Accounts.Update(ctx, a); err != nil {
						return err
					}
				}
			}
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.UserActor(a.ID().Int64()), Action: actionSignIn, Target: userTarget(a), Result: audit.Success,
		})
	})
	if err != nil {
		return nil, err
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
		before := accountFields(a)
		a.Lock(s.d.Now())
		err := s.updateAndRecord(ctx, a, audit.Event{
			Actor: audit.SystemActor, Action: actionLock, Target: userTarget(a), Result: audit.Success,
			Details: changes(before, accountFields(a)),
		})
		if err != nil {
			return err
		}
		if err := s.d.Notifier.Notify(ctx, domain.AccountLocked(a.Email())); err != nil {
			return err
		}
	}
	return nil
}

type CreateUserInput = domain.NewUserInput

// As in the Python version, the profile is not validated when the email is invalid.
func (s *Service) CreateUser(ctx context.Context, actor principal.Principal, in CreateUserInput) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.Service.CreateUser")
	if !actor.IsAdmin() {
		return nil, audit.Deny(ErrNotAllowedCreateUser, actionCreate, nil)
	}
	email, profile, err := domain.ValidateNewUser(in)
	if err != nil {
		return nil, err
	}
	// The user cannot sign in until setting a password through the emailed link.
	unusable, err := s.unusablePassword(ctx)
	if err != nil {
		return nil, err
	}

	var a *domain.Account
	var token domain.PasswordToken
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
		if token, err = s.newPasswordToken(id, domain.PurposeNewUser); err != nil {
			return err
		}
		if err := s.d.PasswordTokens.Save(ctx, token); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: actor.Audit(), Action: actionCreate, Target: userTarget(a), Result: audit.Success,
			Details: map[string]any{"after": accountFields(a)},
		})
	})
	if err != nil {
		return nil, err
	}
	link := domain.PasswordSetupLink(s.d.APHost, token.ID())
	if err := s.d.Notifier.Notify(ctx, domain.NewUserCreated(email, link)); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) SendPasswordResetLink(ctx context.Context, email string) (err error) {
	defer derrors.Wrap(&err, "account.Service.SendPasswordResetLink")
	a, err := s.d.Accounts.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if a == nil {
		err := s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.AnonymousActor, Action: actionRequestPasswordReset, Result: audit.Failure,
			Reason: "email_not_found", Details: map[string]any{"email": email},
		})
		if err != nil {
			return err
		}
		return ErrEmailNotRegistered
	}
	// No mail for a deactivated account, but the same answer as for an active one (ADR-013).
	if !a.IsActive() {
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.AnonymousActor, Action: actionRequestPasswordReset, Target: userTarget(a), Result: audit.Failure,
			Reason: "account_deactivated", Details: map[string]any{"email": email},
		})
	}
	token, err := s.newPasswordToken(a.ID(), domain.PurposeResetPassword)
	if err != nil {
		return err
	}
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.PasswordTokens.Save(ctx, token); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.AnonymousActor, Action: actionRequestPasswordReset, Target: userTarget(a), Result: audit.Success,
		})
	})
	if err != nil {
		return err
	}
	link := domain.PasswordSetupLink(s.d.APHost, token.ID())
	return s.d.Notifier.Notify(ctx, domain.PasswordResetRequested(a.Email(), link))
}

// ExchangeResetCode trades the one-time link code for a token used to set the new password.
func (s *Service) ExchangeResetCode(ctx context.Context, rawCode string) (_ string, _ time.Time, err error) {
	defer derrors.Wrap(&err, "account.Service.ExchangeResetCode")
	code, err := domain.NewTokenSecret(rawCode)
	if err != nil {
		return "", time.Time{}, ErrPasswordTokenNotFound
	}
	var next domain.PasswordToken
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.d.PasswordTokens.Find(ctx, code, domain.LinkPurposes()...)
		if err != nil {
			return err
		}
		if t == nil {
			return ErrPasswordTokenNotFound
		}
		// A link sent before the account was deactivated no longer works.
		if a, err := s.d.Accounts.FindByID(ctx, t.AccountID()); err != nil {
			return err
		} else if a == nil || !a.IsActive() {
			return ErrPasswordTokenNotFound
		}
		if err := s.d.PasswordTokens.Delete(ctx, code); err != nil {
			return err
		}
		if next, err = s.newPasswordToken(t.AccountID(), domain.PurposeSetNewPassword); err != nil {
			return err
		}
		if err := s.d.PasswordTokens.Save(ctx, next); err != nil {
			return err
		}
		// The purpose tells a reset from the first password of a user an admin created.
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.AnonymousActor, Action: actionOpenPasswordLink, Target: userTargetID(t.AccountID()),
			Result: audit.Success, Details: map[string]any{"purpose": t.Purpose().String()},
		})
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return next.ID().Reveal(), next.ExpiresAt(), nil
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, newPassword string) (err error) {
	defer derrors.Wrap(&err, "account.Service.ResetPassword")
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
		if a == nil || !a.IsActive() {
			return ErrPasswordTokenNotFound
		}
		before := accountFields(a)
		if err := s.changePassword(ctx, a, &newPassword); err != nil {
			return err
		}
		if err := s.d.Accounts.Update(ctx, a); err != nil {
			return err
		}
		if err := s.d.PasswordTokens.Delete(ctx, resetToken); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: audit.AnonymousActor, Action: actionSetPassword, Target: userTarget(a), Result: audit.Success,
			Details: changes(before, accountFields(a)),
		})
	})
}

func (s *Service) UpdatePassword(ctx context.Context, actor principal.Principal, current, next *string) (err error) {
	defer derrors.Wrap(&err, "account.Service.UpdatePassword")
	a, err := s.findActor(ctx, actor)
	if errors.Is(err, ErrAccountNotFound) || (err == nil && current == nil) {
		return ErrWrongCurrentPassword
	}
	if err != nil {
		return err
	}
	if ok, _, err := s.d.Hasher.Verify(ctx, a.PasswordHash(), *current); err != nil || !ok {
		// Someone with the user's session may be guessing the password.
		err := s.d.Audit.Record(ctx, audit.Event{
			Actor: actor.Audit(), Action: actionChangePassword, Target: userTarget(a), Result: audit.Failure,
			Reason: "incorrect_password",
		})
		if err != nil {
			return err
		}
		return ErrWrongCurrentPassword
	}
	before := accountFields(a)
	if err := s.changePassword(ctx, a, next); err != nil {
		return err
	}
	return s.updateAndRecord(ctx, a, audit.Event{
		Actor: actor.Audit(), Action: actionChangePassword, Target: userTarget(a), Result: audit.Success,
		Details: changes(before, accountFields(a)),
	})
}

// changePassword changes a; the caller saves it, with its audit record.
func (s *Service) changePassword(ctx context.Context, a *domain.Account, plain *string) error {
	pw, err := domain.ValidateNewPassword(plain)
	if err != nil {
		return err
	}
	hash, err := s.d.Hasher.Hash(ctx, pw)
	if err != nil {
		return err
	}
	return a.ChangePassword(hash)
}

func (s *Service) SendVerificationCode(ctx context.Context, actor principal.Principal) (err error) {
	defer derrors.Wrap(&err, "account.Service.SendVerificationCode")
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
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Codes.Save(ctx, c); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, audit.Event{
			Actor: actor.Audit(), Action: actionSendVerificationCode, Target: userTarget(a), Result: audit.Success,
		})
	})
	if err != nil {
		return err
	}
	return s.d.Notifier.Notify(ctx, domain.VerificationCodeIssued(a.Email(), code))
}

// VerifyEmail sends a new code after too many mistakes.
func (s *Service) VerifyEmail(ctx context.Context, actor principal.Principal, input *string) (err error) {
	defer derrors.Wrap(&err, "account.Service.VerifyEmail")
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
	// Failures are recorded: the code has only 6 digits.
	failed := func(reason string) audit.Event {
		return audit.Event{
			Actor: actor.Audit(), Action: actionVerifyEmail, Target: userTarget(a), Result: audit.Failure, Reason: reason,
		}
	}
	saveCode := func(e audit.Event) error {
		return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
			if err := s.d.Codes.Save(ctx, c); err != nil {
				return err
			}
			return s.d.Audit.Record(ctx, e)
		})
	}
	switch c.Check(input, s.d.Now()) {
	case domain.CodeVerified:
		before := accountFields(a)
		a.VerifyEmail()
		return s.updateAndRecord(ctx, a, audit.Event{
			Actor: actor.Audit(), Action: actionVerifyEmail, Target: userTarget(a), Result: audit.Success,
			Details: changes(before, accountFields(a)),
		})
	case domain.CodeMissing:
		if err := s.d.Audit.Record(ctx, failed("code_missing")); err != nil {
			return err
		}
		return ErrVerificationCodeMismatch
	case domain.CodeMismatch:
		if err := saveCode(failed("code_mismatch")); err != nil {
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
		if err := saveCode(failed("code_reissued")); err != nil {
			return err
		}
		if err := s.d.Notifier.Notify(ctx, domain.VerificationCodeIssued(a.Email(), code)); err != nil {
			return err
		}
		return ErrVerificationCodeReissued
	}
}

func (s *Service) findActor(ctx context.Context, actor principal.Principal) (*domain.Account, error) {
	id, err := domain.NewID(actor.AccountID())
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

// newPasswordToken makes a token with a random secret; the caller saves it, with its audit record.
func (s *Service) newPasswordToken(id domain.ID, purpose domain.PasswordTokenPurpose) (domain.PasswordToken, error) {
	raw, err := secret.RandomString(64)
	if err != nil {
		return domain.PasswordToken{}, err
	}
	tokenSecret, err := domain.NewTokenSecret(raw)
	if err != nil {
		return domain.PasswordToken{}, err
	}
	t, err := domain.NewPasswordToken(tokenSecret, id, purpose, s.d.Now())
	if err != nil {
		return domain.PasswordToken{}, err
	}
	return t, nil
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

// unusablePassword hashes a random password that nobody knows.
func (s *Service) unusablePassword(ctx context.Context) (domain.PasswordHash, error) {
	random, err := secret.RandomString(32)
	if err != nil {
		return domain.PasswordHash{}, err
	}
	pw, err := domain.NewPassword(random)
	if err != nil {
		return domain.PasswordHash{}, err
	}
	return s.d.Hasher.Hash(ctx, pw)
}
