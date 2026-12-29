package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// AllowAuthorizationUsecase keeps that the person allowed the app what it asks for, from the consent
// screen (POST /api/v3/authorization-requests/{id}/allow, ADR-026 §5). The browser then resumes the
// request, which issues the code for the sign-in.
type AllowAuthorizationUsecase struct{ authorizer }

type AllowAuthorizationInput struct {
	Actor     principal.Principal
	RequestID string // from the path
}

func NewAllowAuthorizationUsecase(deps AuthorizationDeps) *AllowAuthorizationUsecase {
	return &AllowAuthorizationUsecase{authorizer{deps: deps}}
}

// Run is ErrAuthorizationRequestNotFound unless the request is open.
func (u *AllowAuthorizationUsecase) Run(ctx context.Context, in AllowAuthorizationInput) (err error) {
	defer derrors.Wrap(&err, "session.AllowAuthorizationUsecase.Run")
	r, _, err := u.openRequest(ctx, in.Actor, in.RequestID)
	if err != nil {
		return err
	}
	account, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.ConsentPort.Give(ctx, r.Client(), account, r.Scopes(), r.APIScopes())
}
