package main

import (
	"context"
	"errors"
	"fmt"

	grantapp "github.com/IT-TEPPEN/auth/internal/grant/app"
	grantdomain "github.com/IT-TEPPEN/auth/internal/grant/domain"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
)

// tokenGrants implements session's TokenGrantPort with the grant use cases.
type tokenGrants struct {
	createTokenGrantInternalUsecase *grantapp.CreateTokenGrantInternalUsecase
}

func (g tokenGrants) Create(ctx context.Context, token sessiondomain.StandardAccessToken, authorizationDetails string) error {
	err := g.createTokenGrantInternalUsecase.Run(ctx, grantapp.CreateTokenGrantInternalInput{
		TokenID: token.JWTID().String(), AppID: token.Client().String(), SystemUserID: token.Subject().String(),
		API: token.Audience().String(), AuthorizationDetails: authorizationDetails,
		IssuedAt: token.IssuedAt(), ExpiresAt: token.ExpiresAt(),
	})
	if errors.Is(err, grantdomain.ErrInvalidAuthorizationDetails) {
		return fmt.Errorf("%w: %v", sessionapp.ErrInvalidAuthorizationDetails, err)
	}
	return err
}
