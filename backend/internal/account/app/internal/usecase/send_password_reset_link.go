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

// SendPasswordResetLinkUsecase mails a reset link to whoever asks with the address
// (POST /api/auth/reset-password-send-url).
type SendPasswordResetLinkUsecase struct{ deps SendPasswordResetLinkDeps }

type SendPasswordResetLinkDeps struct {
	AccountRepository domain.AccountRepository
	NotifierPort      port.NotifierPort
	// AuditLogPort records the requests that change nothing.
	AuditLogPort port.AuditLogPort
	// APHost is the host used in email links (AP_HOST).
	APHost string
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type SendPasswordResetLinkInput struct {
	Email string
}

func NewSendPasswordResetLinkUsecase(deps SendPasswordResetLinkDeps) *SendPasswordResetLinkUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &SendPasswordResetLinkUsecase{deps: deps}
}

func (u *SendPasswordResetLinkUsecase) Run(ctx context.Context, input SendPasswordResetLinkInput) (err error) {
	defer derrors.Wrap(&err, "account.SendPasswordResetLinkUsecase.Run")
	a, err := u.deps.AccountRepository.FindByEmail(ctx, input.Email)
	if err != nil {
		return err
	}
	if a == nil {
		err := u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: audit.AnonymousActor, Action: actionRequestPasswordReset, Result: audit.Failure,
			Reason: "email_not_found", Details: map[string]any{"email": input.Email},
		})
		if err != nil {
			return err
		}
		return ErrEmailNotRegistered
	}
	link, err := newTokenSecret()
	if err != nil {
		return err
	}
	err = u.deps.AccountRepository.Update(ctx, a.ID(), func(ctx context.Context, a *domain.Account) error {
		return a.RequestPasswordReset(link, u.deps.Now())
	})
	// No mail for a deactivated account, but the same answer as for an active one (ADR-013).
	if errors.Is(err, domain.ErrDeactivated) {
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: audit.AnonymousActor, Action: actionRequestPasswordReset, Target: userTarget(a), Result: audit.Failure,
			Reason: "account_deactivated", Details: map[string]any{"email": input.Email},
		})
	}
	if err != nil {
		return err
	}
	return u.deps.NotifierPort.Notify(ctx, domain.PasswordResetRequested(a.Email(), domain.PasswordSetupLink(u.deps.APHost, link)))
}
