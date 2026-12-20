package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// deviceCodeLength gives a device_code of about 256 bits.
const deviceCodeLength = 43

// RegisterKeyUsecase: an app asks for the approval with a new key, without signing in
// (POST /oauth2/device_authorization, ADR-026 §8, RFC 8628 §3.1).
type RegisterKeyUsecase struct{ deps RegisterKeyDeps }

type RegisterKeyDeps struct {
	AppRepository       domain.AppRepository
	ClientAssertionPort port.ClientAssertionPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RegisterKeyInput struct {
	ClientID  string
	Assertion string // signed with the new key, which is in its header
	From      string // the IP address the request came from
}

type RegisterKeyOutput struct {
	UserCode   domain.UserCode
	DeviceCode string // only its hash is stored
}

func NewRegisterKeyUsecase(deps RegisterKeyDeps) *RegisterKeyUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RegisterKeyUsecase{deps: deps}
}

// Run returns domain.ErrAppNotFound for an unknown client_id.
func (u *RegisterKeyUsecase) Run(ctx context.Context, in RegisterKeyInput) (_ RegisterKeyOutput, err error) {
	defer derrors.Wrap(&err, "client.RegisterKeyUsecase.Run")
	appID, err := domain.NewAppID(in.ClientID)
	if err != nil {
		return RegisterKeyOutput{}, domain.ErrAppNotFound
	}
	key, err := u.deps.ClientAssertionPort.KeyOf(ctx, in.Assertion, appID)
	if err != nil {
		return RegisterKeyOutput{}, err
	}
	letters, err := secret.RandomStringOf(domain.UserCodeLetters, 8)
	if err != nil {
		return RegisterKeyOutput{}, err
	}
	userCode, err := domain.NewUserCode(letters)
	if err != nil {
		return RegisterKeyOutput{}, err
	}
	deviceCode, err := secret.RandomString(deviceCodeLength)
	if err != nil {
		return RegisterKeyOutput{}, err
	}
	hash, err := domain.NewDeviceCodeHash(secret.Hash(deviceCode))
	if err != nil {
		return RegisterKeyOutput{}, err
	}
	now := u.deps.Now()
	request := domain.RegistrationRequest{UserCode: userCode, DeviceCode: hash, Key: key, From: in.From}
	if err := u.deps.AppRepository.Update(ctx, appID, func(app *domain.App) error { return app.Register(request, now) }); err != nil {
		return RegisterKeyOutput{}, err
	}
	return RegisterKeyOutput{UserCode: userCode, DeviceCode: deviceCode}, nil
}
