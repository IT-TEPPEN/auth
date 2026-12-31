package app

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/grant/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// CreateTokenGrantInternalUsecase: the session context is about to hand out a token that stands for a
// grant. It has checked that the app may issue tokens as the system user for the API.
type CreateTokenGrantInternalUsecase struct{ deps CreateTokenGrantInternalDeps }

type CreateTokenGrantInternalDeps struct {
	TokenGrantRepository domain.TokenGrantRepository
}

type CreateTokenGrantInternalInput struct {
	TokenID              string
	AppID                string
	SystemUserID         string
	API                  string // its identifier
	AuthorizationDetails string // JSON
	IssuedAt, ExpiresAt  time.Time
}

func NewCreateTokenGrantInternalUsecase(deps CreateTokenGrantInternalDeps) *CreateTokenGrantInternalUsecase {
	return &CreateTokenGrantInternalUsecase{deps: deps}
}

// Run returns domain.ErrInvalidAuthorizationDetails if the app must write them otherwise.
func (u *CreateTokenGrantInternalUsecase) Run(ctx context.Context, in CreateTokenGrantInternalInput) (err error) {
	defer derrors.Wrap(&err, "grant.CreateTokenGrantInternalUsecase.Run")
	id, errID := domain.NewTokenGrantID(in.TokenID)
	app, errApp := domain.NewAppID(in.AppID)
	systemUser, errSystemUser := domain.NewSystemUserID(in.SystemUserID)
	api, errAPI := domain.NewAPIIdentifier(in.API)
	validity, errValidity := domain.NewValidity(in.IssuedAt, in.ExpiresAt)
	if err := errors.Join(errID, errApp, errSystemUser, errAPI, errValidity); err != nil {
		return err
	}
	details, err := domain.NewAuthorizationDetails(api, in.AuthorizationDetails)
	if err != nil {
		return err
	}
	grant, err := domain.NewTokenGrant(id, app, systemUser, details, validity)
	if err != nil {
		return err
	}
	return u.deps.TokenGrantRepository.Create(ctx, grant)
}
