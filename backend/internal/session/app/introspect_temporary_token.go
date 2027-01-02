package app

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// IntrospectTemporaryTokenUsecase: an approved app asks, each time its API is called with a temporary
// token, whether the token is still good and what it allows (POST /oauth2/introspect, RFC 7662, ADR-015).
type IntrospectTemporaryTokenUsecase struct{ deps IntrospectTemporaryTokenDeps }

type IntrospectTemporaryTokenDeps struct {
	TokenAssertionPort           TokenAssertionPort
	ApprovedAppPort              ApprovedAppPort
	SystemUserPort               SystemUserPort
	APIPort                      APIPort
	TemporaryTokenRepository     domain.TemporaryTokenRepository
	StandardAccessTokenCodecPort StandardAccessTokenCodecPort
	AuditLogPort                 AuditLogPort
}

type IntrospectTemporaryTokenInput struct {
	ClientID        string // may be "": the assertion names the app
	ClientAssertion string
	Token           string
}

type IntrospectTemporaryTokenOutput struct {
	Active *ActiveTemporaryToken // nil if the app must refuse the token; why is not told (RFC 7662 §2.2)
}

type ActiveTemporaryToken struct {
	Token *domain.TemporaryToken
	// SystemUserScopes are those the system user that handed the token over has at the API now. The token
	// allows nothing beyond them.
	SystemUserScopes domain.ScopeSet
}

func NewIntrospectTemporaryTokenUsecase(deps IntrospectTemporaryTokenDeps) *IntrospectTemporaryTokenUsecase {
	return &IntrospectTemporaryTokenUsecase{deps: deps}
}

// Run is ErrClientNotAuthenticated for an app that is not approved, or was stopped.
func (u *IntrospectTemporaryTokenUsecase) Run(ctx context.Context, in IntrospectTemporaryTokenInput) (_ IntrospectTemporaryTokenOutput, err error) {
	defer derrors.Wrap(&err, "session.IntrospectTemporaryTokenUsecase.Run")
	client, app, err := authenticateApprovedApp(ctx, u.deps.TokenAssertionPort, u.deps.ApprovedAppPort, in.ClientID, in.ClientAssertion)
	if err != nil {
		return IntrospectTemporaryTokenOutput{}, err
	}
	token, err := u.receivedToken(ctx, client, app.API, in.Token)
	if err != nil || token == nil {
		return IntrospectTemporaryTokenOutput{}, err
	}
	// The app that handed it over, and its system user, must still be allowed what issuing it took.
	handedOver := token.AccessToken()
	issuedTo, err := u.deps.ApprovedAppPort.Find(ctx, handedOver.Client())
	if err != nil || issuedTo == nil {
		return IntrospectTemporaryTokenOutput{}, err
	}
	request := systemUserTokenRequest{app: handedOver.Client(), subject: handedOver.Subject(), audience: handedOver.Audience()}
	scopes, err := request.usableScopes(ctx, u.deps.SystemUserPort, u.deps.APIPort)
	switch {
	case refusedPart(err) != "":
		return IntrospectTemporaryTokenOutput{}, nil
	case err != nil:
		return IntrospectTemporaryTokenOutput{}, err
	}
	return IntrospectTemporaryTokenOutput{Active: &ActiveTemporaryToken{Token: token, SystemUserScopes: scopes}}, nil
}

// receivedToken is nil unless raw is a temporary token for api, client's own, that has not expired. One
// for another API is recorded: it may have been stolen.
func (u *IntrospectTemporaryTokenUsecase) receivedToken(ctx context.Context, client domain.ClientID, api domain.ResourceAudience, raw string) (*domain.TemporaryToken, error) {
	accessToken, err := u.deps.StandardAccessTokenCodecPort.Verify(ctx, raw, api)
	var other *domain.WrongAudienceError
	switch {
	case errors.As(err, &other):
		return nil, u.deps.AuditLogPort.Record(ctx, introspectedByAnotherAPI(other.Token, client))
	case refusesToken(err):
		return nil, nil
	case err != nil:
		return nil, err
	}
	return u.deps.TemporaryTokenRepository.Find(ctx, accessToken.JWTID())
}

func introspectedByAnotherAPI(token domain.StandardAccessToken, askedBy domain.ClientID) audit.Event {
	event := tokenOfAnotherAPI(token, askedBy)
	event.Action = actionIntrospectToken
	return event
}
