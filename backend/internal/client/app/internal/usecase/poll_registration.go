package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// PollRegistrationUsecase: an app asks, signing with the key it asked with, whether an administrator
// approved it (POST /oauth2/device_authorization/status, ADR-026 §8).
type PollRegistrationUsecase struct{ deps PollRegistrationDeps }

type PollRegistrationDeps struct {
	AppRepository       domain.AppRepository
	ClientAssertionPort port.ClientAssertionPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type PollRegistrationInput struct {
	ClientID   string
	DeviceCode string
	Assertion  string
}

func NewPollRegistrationUsecase(deps PollRegistrationDeps) *PollRegistrationUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &PollRegistrationUsecase{deps: deps}
}

// Run returns nil once the app is approved; until then ErrRegistrationPending, and
// ErrRegistrationRejected, domain.ErrRegistrationExpired or domain.ErrSlowDown (RFC 8628 §3.5). A
// device_code of another app is domain.ErrRegistrationNotFound.
func (u *PollRegistrationUsecase) Run(ctx context.Context, in PollRegistrationInput) (err error) {
	defer derrors.Wrap(&err, "client.PollRegistrationUsecase.Run")
	appID, err := domain.NewAppID(in.ClientID)
	if err != nil {
		return domain.ErrRegistrationNotFound
	}
	hash, err := domain.NewDeviceCodeHash(secret.Hash(in.DeviceCode))
	if err != nil {
		return err
	}
	app, err := u.deps.AppRepository.FindByDeviceCode(ctx, hash)
	if err != nil {
		return err
	}
	if app == nil || app.ID() != appID {
		return domain.ErrRegistrationNotFound
	}
	registration, _ := app.RegistrationByDeviceCode(hash)
	if err := u.deps.ClientAssertionPort.Check(ctx, in.Assertion, appID, registration.Key); err != nil {
		return err
	}
	var (
		status domain.RegistrationStatus
		answer error
	)
	err = u.deps.AppRepository.Update(ctx, appID, func(app *domain.App) error {
		status, answer = app.Poll(hash, u.deps.Now())
		if errors.Is(answer, domain.ErrRegistrationNotFound) {
			return answer
		}
		return nil // the time of the question is kept, whatever the answer
	})
	switch {
	case err != nil:
		return err
	case answer != nil:
		return answer
	case status == domain.RegistrationApproved:
		return nil
	case status == domain.RegistrationRejected:
		return ErrRegistrationRejected
	}
	return ErrRegistrationPending
}
