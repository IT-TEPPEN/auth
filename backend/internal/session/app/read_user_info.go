package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ReadUserInfoUsecase answers userinfo: the claims, as they are now, of the person an app's access
// token is for (ADR-028).
type ReadUserInfoUsecase struct{ deps ReadUserInfoDeps }

type ReadUserInfoDeps struct {
	StandardAccessTokenCodecPort StandardAccessTokenCodecPort
	ClientStatusPort             ClientStatusPort
	SubjectReaderPort            SubjectReaderPort
	// ResourceAudience is the auth app's own API, which the access tokens of apps are for.
	ResourceAudience domain.ResourceAudience
}

type ReadUserInfoInput struct {
	AccessToken string
}

type ReadUserInfoOutput struct {
	Claims map[string]any
}

func NewReadUserInfoUsecase(deps ReadUserInfoDeps) *ReadUserInfoUsecase {
	return &ReadUserInfoUsecase{deps: deps}
}

// Run is ErrInvalidAccessToken or ErrAccessTokenExpired for a token it refuses: one not a person's,
// of a person deactivated or gone, or of an app an administrator stopped (ADR-026 §4). A token without
// openid is domain.ErrOpenIDScopeRequired: it was not given for signing the person in, which is no
// refusal of a permission (nothing to record).
func (u *ReadUserInfoUsecase) Run(ctx context.Context, input ReadUserInfoInput) (_ ReadUserInfoOutput, err error) {
	defer derrors.Wrap(&err, "session.ReadUserInfoUsecase.Run")
	token, err := u.deps.StandardAccessTokenCodecPort.Verify(ctx, input.AccessToken, u.deps.ResourceAudience)
	switch {
	case errors.Is(err, domain.ErrTokenExpired):
		return ReadUserInfoOutput{}, ErrAccessTokenExpired
	case errors.Is(err, domain.ErrTokenMissing), errors.Is(err, domain.ErrNotStandardToken),
		errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrTokenAudience):
		return ReadUserInfoOutput{}, fmt.Errorf("%w: %w", ErrInvalidAccessToken, err)
	case err != nil:
		return ReadUserInfoOutput{}, err
	}
	account, ok := token.Subject().AccountID()
	if !ok {
		return ReadUserInfoOutput{}, ErrInvalidAccessToken
	}
	if !token.Scopes().Contains(domain.OpenID) {
		return ReadUserInfoOutput{}, domain.ErrOpenIDScopeRequired
	}
	active, err := u.deps.ClientStatusPort.IsActive(ctx, token.Client())
	switch {
	case err != nil:
		return ReadUserInfoOutput{}, err
	case !active:
		return ReadUserInfoOutput{}, ErrInvalidAccessToken
	}
	person, err := u.deps.SubjectReaderPort.Subject(ctx, account)
	switch {
	case err != nil:
		return ReadUserInfoOutput{}, err
	case person == nil, person.Deactivated:
		return ReadUserInfoOutput{}, ErrInvalidAccessToken
	}
	return ReadUserInfoOutput{Claims: domain.UserInfoClaims(*person, token.Scopes())}, nil
}
