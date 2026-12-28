package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// CreateUserUsecase: an admin creates a user, who sets the first password through the emailed link
// (POST /api/auth/users).
type CreateUserUsecase struct{ deps CreateUserDeps }

type CreateUserDeps struct {
	AccountRepository  domain.AccountRepository
	PasswordHasherPort port.PasswordHasherPort
	NotifierPort       port.NotifierPort
	// APHost is the host used in email links (AP_HOST).
	APHost string
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type CreateUserInput struct {
	Actor principal.Principal
	Email *string
	ProfileInput
}

type CreateUserOutput struct {
	Account *domain.Account
}

func NewCreateUserUsecase(deps CreateUserDeps) *CreateUserUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &CreateUserUsecase{deps: deps}
}

func (u *CreateUserUsecase) Run(ctx context.Context, input CreateUserInput) (_ CreateUserOutput, err error) {
	defer derrors.Wrap(&err, "account.CreateUserUsecase.Run")
	by, err := domain.NewID(input.Actor.AccountID())
	if err != nil || !input.Actor.IsAdmin() {
		return CreateUserOutput{}, audit.Deny(ErrNotAllowedCreateUser, actionCreate, nil)
	}
	email, profile, err := validateNewUser(input)
	if err != nil {
		return CreateUserOutput{}, err
	}
	// The user cannot sign in until setting a password through the link.
	unusable, err := unusablePassword(ctx, u.deps.PasswordHasherPort)
	if err != nil {
		return CreateUserOutput{}, err
	}
	link, err := newTokenSecret()
	if err != nil {
		return CreateUserOutput{}, err
	}
	id, err := u.deps.AccountRepository.NextID(ctx)
	if err != nil {
		return CreateUserOutput{}, err
	}
	a, err := domain.CreateByAdmin(id, by, email, unusable, profile, link, u.deps.Now())
	if err != nil {
		return CreateUserOutput{}, err
	}
	if err := u.deps.AccountRepository.Create(ctx, a); err != nil {
		return CreateUserOutput{}, err
	}
	if err := u.deps.NotifierPort.Notify(ctx, domain.NewUserCreated(email, domain.PasswordSetupLink(u.deps.APHost, link))); err != nil {
		return CreateUserOutput{}, err
	}
	return CreateUserOutput{Account: a}, nil
}

// validateNewUser does not check the profile when the email is invalid (ADR-008).
func validateNewUser(input CreateUserInput) (domain.Email, *domain.Profile, error) {
	var v validation.Violations
	raw, err := domain.Required(input.Email)
	v.Add("email", err)
	var email domain.Email
	if err == nil {
		email, err = domain.NewEmail(raw)
		v.Add("email", err)
	}
	if err := v.Err(); err != nil {
		return domain.Email{}, nil, err
	}
	profile, err := validateProfile(input.ProfileInput)
	if err != nil {
		return domain.Email{}, nil, err
	}
	return email, profile, nil
}
