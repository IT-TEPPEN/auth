package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// authenticateApprovedApp returns the app that signed assertion about itself (private_key_jwt, OIDC Core
// §9), or ErrClientNotAuthenticated. An assertion about one of its system users asks for a token instead.
// clientID may be "": the assertion names the app.
func authenticateApprovedApp(ctx context.Context, assertions TokenAssertionPort, apps ApprovedAppPort, clientID, assertion string) (domain.ClientID, *ApprovedApp, error) {
	signed, err := assertions.Check(ctx, assertion)
	switch {
	case errors.Is(err, ErrInvalidAssertion):
		return domain.ClientID{}, nil, fmt.Errorf("%w: %w", ErrClientNotAuthenticated, err)
	case err != nil:
		return domain.ClientID{}, nil, err
	case signed.Subject != signed.App.String(), clientID != "" && clientID != signed.App.String():
		return domain.ClientID{}, nil, ErrClientNotAuthenticated
	}
	app, err := apps.Find(ctx, signed.App)
	switch {
	case err != nil:
		return domain.ClientID{}, nil, err
	case app == nil:
		return domain.ClientID{}, nil, ErrClientNotAuthenticated
	}
	return signed.App, app, nil
}
