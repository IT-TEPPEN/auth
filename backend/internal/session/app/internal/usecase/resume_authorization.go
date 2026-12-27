package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ResumeAuthorizationUsecase completes a kept request once the user has signed in (GET
// /oauth2/authorize/callback).
type ResumeAuthorizationUsecase struct{ authorizer }

type ResumeAuthorizationInput struct {
	RequestID string
	SignInKey string // the sign-in cookie; empty if none
}

func NewResumeAuthorizationUsecase(deps AuthorizationDeps) *ResumeAuthorizationUsecase {
	return &ResumeAuthorizationUsecase{authorizer{deps: deps}}
}

// Run sends the user back to the sign-in screen if the sign-in will not do, and is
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
	err = u.deps.AuthorizationRequestRepository.Update(ctx, id, func(r *domain.AuthorizationRequest) error {
		if !r.IsOpen(u.now()) {
			return ErrAuthorizationRequestNotFound
		}
		// The administrator may have withdrawn the approval meanwhile.
		_, client, err := u.client(ctx, r.Client().String())
		if errors.Is(err, ErrUnknownClient) || (err == nil && !client.Approved) {
			return ErrConsentRequired
		}
		if err != nil {
			return err
		}
		if !r.Accepts(signIn) {
			next = Authorization{SignInFor: id.String()}
			return errSignInFirst
		}
		next, err = u.issueCode(r, signIn)
		return err
	})
	if errors.Is(err, errSignInFirst) {
		return next, nil
	}
	return next, err
}

// errSignInFirst leaves the request as it is.
var errSignInFirst = errors.New("sign in first")
