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
	Accounts       domain.AccountRepository
	Attempts       domain.SignInAttemptRepository
	PasswordTokens domain.PasswordTokenRepository
	Codes          domain.VerificationCodeRepository
	Hasher         port.PasswordHasherPort
	Notifier       port.NotifierPort
	Audit          port.AuditLogPort
	Organizations  port.OrganizationDirectoryPort
	Sessions       port.SessionRevokerPort
	SystemUsers    port.ManagedSystemUsersPort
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
					if err := s.d.Accounts.Save(ctx, a); err != nil {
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
		_, err := s.update(ctx, a.ID(), func(a *domain.Account) error {
			a.Lock(s.d.Now())
			return nil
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
		if token, err = s.newUserLink(id); err != nil {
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

// Account is used by the session context to build token claims. Returns nil if not found.
func (s *Service) Account(ctx context.Context, id int64) (_ *domain.Account, err error) {
	defer derrors.Wrap(&err, "account.Service.Account")
	accountID, err := domain.NewID(id)
	if err != nil {
		return nil, nil
	}
	return s.d.Accounts.FindByID(ctx, accountID)
}

// newUserLink is the link with which a user created by an admin sets the first password.
func (s *Service) newUserLink(id domain.ID) (domain.PasswordToken, error) {
	secret, err := newTokenSecret()
	if err != nil {
		return domain.PasswordToken{}, err
	}
	return domain.NewPasswordToken(secret, id, domain.PurposeNewUser, s.d.Now())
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
