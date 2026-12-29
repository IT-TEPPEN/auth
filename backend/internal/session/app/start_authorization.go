package app

import (
	"context"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// StartAuthorizationUsecase takes an app's request to sign a person in (GET /oauth2/authorize). It
// issues the code at once if the browser's sign-in will do and the app needs no consent; otherwise
// it keeps the request and sends the user to the sign-in or the consent screen.
type StartAuthorizationUsecase struct{ authorizer }

type StartAuthorizationInput struct {
	ClientID            string
	RedirectURI         string
	Scopes              []string
	Resources           []string // API identifiers (RFC 8707); none for the auth app's own API
	State               string
	Nonce               string
	CodeChallenge       string
	CodeChallengeMethod string
	Prompt              []string
	MaxAge              *uint  // seconds
	SignInKey           string // the sign-in cookie; empty if none
}

func NewStartAuthorizationUsecase(deps AuthorizationDeps) *StartAuthorizationUsecase {
	return &StartAuthorizationUsecase{authorizer{deps: deps}}
}

func (u *StartAuthorizationUsecase) Run(ctx context.Context, in StartAuthorizationInput) (_ Authorization, err error) {
	defer derrors.Wrap(&err, "session.StartAuthorizationUsecase.Run")
	values, client, err := u.values(ctx, in)
	if err != nil {
		return Authorization{}, err
	}
	rawID, err := secret.RandomString(authorizationRequestIDLength)
	if err != nil {
		return Authorization{}, err
	}
	id, err := domain.NewAuthorizationRequestID(rawID)
	if err != nil {
		return Authorization{}, err
	}
	r, err := domain.NewAuthorizationRequest(id, values, u.now())
	if err != nil {
		return Authorization{}, err
	}
	signIn, err := u.currentSignIn(ctx, in.SignInKey)
	if err != nil {
		return Authorization{}, err
	}
	next, err := u.proceed(ctx, r, client, signIn)
	if err != nil {
		return Authorization{}, err
	}
	if err := u.deps.AuthorizationRequestRepository.Create(ctx, r); err != nil {
		return Authorization{}, err
	}
	return next, nil
}

func (u *StartAuthorizationUsecase) values(ctx context.Context, in StartAuthorizationInput) (domain.AuthorizationRequestValues, *SSOClient, error) {
	var v domain.AuthorizationRequestValues
	clientID, client, err := u.client(ctx, in.ClientID)
	if err != nil {
		return v, nil, err
	}
	if !slices.Contains(client.RedirectURIs, in.RedirectURI) {
		return v, nil, ErrRedirectURINotRegistered
	}
	v.Client, v.Interactive = clientID, true
	if v.RedirectURI, err = domain.NewRedirectURI(in.RedirectURI); err != nil {
		return v, nil, err
	}
	if v.Requested, err = requestedScopes(in.Scopes); err != nil {
		return v, nil, err
	}
	if v.Delegated, err = requestedScopes(client.DelegatedScopes); err != nil {
		return v, nil, err
	}
	v.DelegatedAPIScopes = client.DelegatedAPIScopes
	if v.OwnAPI, v.APIs, err = u.requestedAPIs(ctx, in.Resources); err != nil {
		return v, nil, err
	}
	if v.State, err = domain.NewState(in.State); err != nil {
		return v, nil, err
	}
	if v.Nonce, err = domain.NewNonce(in.Nonce); err != nil {
		return v, nil, err
	}
	v.PKCEOptional = client.PKCEOptional
	if in.CodeChallenge != "" || in.CodeChallengeMethod != "" {
		if v.Challenge, err = domain.NewCodeChallenge(in.CodeChallenge, in.CodeChallengeMethod); err != nil {
			return v, nil, err
		}
	}
	for _, p := range in.Prompt {
		switch p {
		case "none":
			if len(in.Prompt) > 1 {
				return v, nil, ErrInvalidPrompt
			}
			v.Interactive = false
		case "login":
			zero := time.Duration(0)
			v.MaxAge = &zero
		}
	}
	if in.MaxAge != nil && v.MaxAge == nil {
		maxAge := time.Duration(*in.MaxAge) * time.Second
		v.MaxAge = &maxAge
	}
	return v, client, nil
}

// maxResources bounds the APIs one request makes us look up.
const maxResources = 20

// requestedAPIs is ErrUnknownResource unless every resource is an API's identifier.
func (u *StartAuthorizationUsecase) requestedAPIs(ctx context.Context, resources []string) (ownAPI bool, others []domain.APIID, err error) {
	if len(resources) > maxResources {
		return false, nil, ErrTooManyResources
	}
	for _, resource := range resources {
		if resource == u.deps.ResourceAudience.String() {
			ownAPI = true
			continue
		}
		rawID, err := u.deps.APIPort.IDOf(ctx, resource)
		if err != nil {
			return false, nil, err
		}
		if rawID == "" {
			return false, nil, ErrUnknownResource
		}
		id, err := domain.NewAPIID(rawID)
		if err != nil {
			return false, nil, err
		}
		others = append(others, id)
	}
	return ownAPI || len(resources) == 0, others, nil
}

// requestedScopes ignores duplicates and scopes that are not scope-tokens: nothing would grant them.
func requestedScopes(names []string) (domain.ScopeSet, error) {
	var scopes []domain.Scope
	for _, name := range names {
		s, err := domain.NewScope(name)
		if err != nil || slices.Contains(scopes, s) {
			continue
		}
		scopes = append(scopes, s)
	}
	return domain.NewScopeSet(scopes...)
}
