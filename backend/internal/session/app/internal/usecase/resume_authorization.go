package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ResumeAuthorizationUsecase continues a kept request after the sign-in or the consent screen (GET
// /oauth2/authorize/callback).
type ResumeAuthorizationUsecase struct{ authorizer }

type ResumeAuthorizationInput struct {
	RequestID string
	SignInKey string // the sign-in cookie; empty if none
}

func NewResumeAuthorizationUsecase(deps AuthorizationDeps) *ResumeAuthorizationUsecase {
	return &ResumeAuthorizationUsecase{authorizer{deps: deps}}
}

// Run sends the user back to the sign-in or the consent screen until the request can issue its
// code, and back to the app with Refused once the person refused it. It is
// ErrAuthorizationRequestNotFound once the request has expired or issued its code.
func (u *ResumeAuthorizationUsecase) Run(ctx context.Context, in ResumeAuthorizationInput) (_ Authorization, err error) {
	defer derrors.Wrap(&err, "session.ResumeAuthorizationUsecase.Run")
	id, err := domain.NewAuthorizationRequestID(in.RequestID)
	if err != nil {
		return Authorization{}, ErrAuthorizationRequestNotFound
	}
	signIn, err := u.currentSignIn(ctx, in.SignInKey)
	if err != nil {
		return Authorization{}, err
	}
	var next Authorization
	err = u.deps.AuthorizationRequestRepository.Update(ctx, id, func(ctx context.Context, r *domain.AuthorizationRequest) error {
		now := u.now()
		if r.IsRefused(now) {
			next = Authorization{Refused: true, RedirectURI: r.RedirectURI().String(), State: r.State().String()}
			return errUnchanged
		}
		if !r.IsOpen(now) {
			return ErrAuthorizationRequestNotFound
		}
		_, client, err := u.client(ctx, r.Client().String())
		if errors.Is(err, ErrUnknownClient) { // the app's SSO settings were removed meanwhile
			return ErrAuthorizationRequestNotFound
		}
		if err != nil {
			return err
		}
		if next, err = u.proceed(ctx, r, client, signIn); err != nil {
			return err
		}
		if next.Code == "" {
			return errUnchanged
		}
		return nil
	})
	if errors.Is(err, errUnchanged) {
		return next, nil
	}
	return next, err
}

// errUnchanged leaves the request as it is.
var errUnchanged = errors.New("unchanged")
