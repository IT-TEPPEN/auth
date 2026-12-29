package app

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// GetAuthorizationRequestUsecase shows the consent screen what an app asks for (GET
// /api/v3/authorization-requests/{id}, ADR-026 §5).
type GetAuthorizationRequestUsecase struct{ authorizer }

type GetAuthorizationRequestInput struct {
	Actor     principal.Principal
	RequestID string // from the path
}

type GetAuthorizationRequestOutput struct {
	ClientID string
	AppName  string
	Approved bool     // by an administrator
	Owners   []int64  // account IDs
	Scopes   []string // the auth app's own
	APIs     []DescribedAPI
}

func NewGetAuthorizationRequestUsecase(deps AuthorizationDeps) *GetAuthorizationRequestUsecase {
	return &GetAuthorizationRequestUsecase{authorizer{deps: deps}}
}

// Run is ErrAuthorizationRequestNotFound unless the request is open.
func (u *GetAuthorizationRequestUsecase) Run(ctx context.Context, in GetAuthorizationRequestInput) (_ GetAuthorizationRequestOutput, err error) {
	defer derrors.Wrap(&err, "session.GetAuthorizationRequestUsecase.Run")
	r, client, err := u.openRequest(ctx, in.Actor, in.RequestID)
	if err != nil {
		return GetAuthorizationRequestOutput{}, err
	}
	out := GetAuthorizationRequestOutput{ClientID: r.Client().String(), AppName: client.Name, Approved: client.Approved, Owners: client.Owners}
	for _, s := range r.Scopes().Scopes() {
		out.Scopes = append(out.Scopes, s.String())
	}
	out.APIs, err = u.deps.APIPort.Describe(ctx, r.APIScopes())
	return out, err
}

// openRequest is the open request a signed-in person decides on, with its app.
func (a authorizer) openRequest(ctx context.Context, actor principal.Principal, rawID string) (*domain.AuthorizationRequest, *SSOClient, error) {
	if !actor.IsUser() {
		return nil, nil, ErrNotSignedIn
	}
	id, err := domain.NewAuthorizationRequestID(rawID)
	if err != nil {
		return nil, nil, ErrAuthorizationRequestNotFound
	}
	r, err := a.deps.AuthorizationRequestRepository.Find(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if !r.IsOpen(a.now()) {
		return nil, nil, ErrAuthorizationRequestNotFound
	}
	_, client, err := a.client(ctx, r.Client().String())
	if errors.Is(err, ErrUnknownClient) {
		return nil, nil, ErrAuthorizationRequestNotFound
	}
	return r, client, err
}
