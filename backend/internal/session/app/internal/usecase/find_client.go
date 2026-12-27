package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
)

// FindClientUsecase reads the app of a client_id, for the library to check the redirect_uri
// against before anything else.
type FindClientUsecase struct{ authorizer }

type FindClientInput struct {
	ClientID string
}

type FindClientOutput struct {
	Client *port.SSOClient
}

func NewFindClientUsecase(deps AuthorizationDeps) *FindClientUsecase {
	return &FindClientUsecase{authorizer{deps: deps}}
}

// Run is ErrUnknownClient if no app signs in with the client_id.
func (u *FindClientUsecase) Run(ctx context.Context, in FindClientInput) (_ FindClientOutput, err error) {
	defer derrors.Wrap(&err, "session.FindClientUsecase.Run")
	_, client, err := u.client(ctx, in.ClientID)
	return FindClientOutput{Client: client}, err
}
