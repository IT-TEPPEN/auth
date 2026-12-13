package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// SignInUsecase checks the email and password (POST /api/auth/sign-in). It sends a warning after 3
// failures in a row and locks the account after 5.
type SignInUsecase struct{ deps SignInDeps }

type SignInDeps struct {
	AccountRepository       domain.AccountRepository
	SignInAttemptRepository domain.SignInAttemptRepository
	PasswordHasherPort      port.PasswordHasherPort
	NotifierPort            port.NotifierPort
	// AuditLogPort records the failures, which change nothing.
	AuditLogPort port.AuditLogPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type SignInInput struct {
	Email    string
	Password string
	Origin   Origin
}

type Origin struct {
	IP        string
	UserAgent string
}

type SignInOutput struct {
	AccountID domain.ID
}

func NewSignInUsecase(deps SignInDeps) *SignInUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &SignInUsecase{deps: deps}
}

func (u *SignInUsecase) Run(ctx context.Context, input SignInInput) (_ SignInOutput, err error) {
	defer derrors.Wrap(&err, "account.SignInUsecase.Run")
	origin := domain.NewOrigin(input.Origin.IP, input.Origin.UserAgent)
	a, err := u.deps.AccountRepository.FindByEmail(ctx, input.Email)
	if err != nil {
		return SignInOutput{}, err
	}
	if a == nil {
		return SignInOutput{}, u.fail(ctx, input.Email, origin, nil, domain.FailureEmailNotFound)
	}
	err = u.deps.AccountRepository.Update(ctx, a.ID(), func(ctx context.Context, a *domain.Account) error {
		ok, rehash, err := u.deps.PasswordHasherPort.Verify(ctx, a.PasswordHash(), input.Password)
		if err != nil {
			return err
		}
		if err := a.SignIn(ok); err != nil {
			return err
		}
		if rehash {
			return u.rehash(ctx, a, input.Password)
		}
		return nil
	})
	var refused domain.SignInRefused
	if errors.As(err, &refused) {
		if err := u.fail(ctx, input.Email, origin, a, refused.Reason); !errors.Is(err, ErrSignInFailed) {
			return SignInOutput{}, err
		}
		if refused.Reason == domain.FailurePasswordIncorrect {
			if err := u.judgeFailures(ctx, a); err != nil {
				return SignInOutput{}, err
			}
		}
		return SignInOutput{}, ErrSignInFailed
	}
	if err != nil {
		return SignInOutput{}, err
	}
	if err := u.deps.SignInAttemptRepository.Record(ctx, domain.SucceededAttempt(input.Email, origin)); err != nil {
		return SignInOutput{}, err
	}
	return SignInOutput{AccountID: a.ID()}, nil
}

// rehash stores a password hashed with an older scheme (migrated data) again with the current one.
// A password that does not meet the current rules, or a hasher failure, keeps the old hash.
func (u *SignInUsecase) rehash(ctx context.Context, a *domain.Account, plain string) error {
	pw, err := domain.NewPassword(plain)
	if err != nil {
		return nil
	}
	hash, err := u.deps.PasswordHasherPort.Hash(ctx, pw)
	if err != nil {
		return nil
	}
	return a.Rehash(hash)
}

// fail records the failed attempt, which counts toward the lock, and its audit record. It returns
// ErrSignInFailed when both are recorded.
func (u *SignInUsecase) fail(ctx context.Context, email string, origin domain.Origin, a *domain.Account, reason domain.FailureReason) error {
	if err := u.deps.SignInAttemptRepository.Record(ctx, domain.FailedAttempt(email, reason, origin)); err != nil {
		return err
	}
	e := audit.Event{
		Actor: audit.AnonymousActor, Action: actionSignIn, Result: audit.Failure,
		Reason: failureCode(reason), Details: map[string]any{"email": email},
	}
	if a != nil {
		e.Target = userTarget(a)
	}
	if err := u.deps.AuditLogPort.Record(ctx, e); err != nil {
		return err
	}
	return ErrSignInFailed
}

// judgeFailures warns or locks after wrong passwords in a row.
func (u *SignInUsecase) judgeFailures(ctx context.Context, a *domain.Account) error {
	recent, err := u.deps.SignInAttemptRepository.RecentResults(ctx, a.Email().String(), domain.LockAfterFailures)
	if err != nil {
		return err
	}
	verdict := domain.JudgeFailures(recent)
	if verdict.Warn {
		if err := u.deps.NotifierPort.Notify(ctx, domain.ConsecutiveFailureWarning(a.Email())); err != nil {
			return err
		}
	}
	if !verdict.Lock {
		return nil
	}
	err = u.deps.AccountRepository.Update(ctx, a.ID(), func(ctx context.Context, a *domain.Account) error {
		a.Lock(u.deps.Now())
		return nil
	})
	if err != nil {
		return err
	}
	return u.deps.NotifierPort.Notify(ctx, domain.AccountLocked(a.Email()))
}
