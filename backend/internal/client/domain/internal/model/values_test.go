package model

import "github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"

// The specs below are what the tests enter; the use cases check the same fields the same way.

type appSpec struct{ Name, Description string }

func appValuesOf(in appSpec) (value.AppValues, error) {
	name, err := value.NewAppName(in.Name)
	if err != nil {
		return value.AppValues{}, err
	}
	description, err := value.NewDescription(in.Description)
	return value.AppValues{Name: name, Description: description}, err
}

type scopeSpec struct{ Name, Description, GrantPolicy string }

func scopesOf(in []scopeSpec) ([]value.Scope, error) {
	scopes := make([]value.Scope, 0, len(in))
	for _, s := range in {
		name, err := value.NewScopeName(s.Name)
		if err != nil {
			return nil, err
		}
		description, err := value.NewDescription(s.Description)
		if err != nil {
			return nil, err
		}
		policy, err := value.NewGrantPolicy(s.GrantPolicy)
		if err != nil {
			return nil, err
		}
		scopes = append(scopes, value.NewScope(name, description, policy))
	}
	return scopes, nil
}

type apiSpec struct {
	Name, Description string
	Scopes            []scopeSpec
}

func apiValuesOf(in apiSpec) (value.APIValues, error) {
	name, err := value.NewAPIName(in.Name)
	if err != nil {
		return value.APIValues{}, err
	}
	description, err := value.NewDescription(in.Description)
	if err != nil {
		return value.APIValues{}, err
	}
	scopes, err := scopesOf(in.Scopes)
	return value.APIValues{Name: name, Description: description, Scopes: scopes}, err
}

type apiChangeSpec struct {
	Name, Description *string
	Scopes            *[]scopeSpec
}

func apiChangeOf(in apiChangeSpec) (value.APIChange, error) {
	var out value.APIChange
	if in.Name != nil {
		name, err := value.NewAPIName(*in.Name)
		if err != nil {
			return value.APIChange{}, err
		}
		out.Name = &name
	}
	if in.Description != nil {
		description, err := value.NewDescription(*in.Description)
		if err != nil {
			return value.APIChange{}, err
		}
		out.Description = &description
	}
	if in.Scopes != nil {
		scopes, err := scopesOf(*in.Scopes)
		if err != nil {
			return value.APIChange{}, err
		}
		out.Scopes = &scopes
	}
	return out, nil
}

type grantSpec struct{ APIID, Scope, Mode string }

func grantRequestOf(in grantSpec) (value.GrantRequest, error) {
	api, err := value.NewAPIID(in.APIID)
	if err != nil {
		return value.GrantRequest{}, err
	}
	scope, err := value.NewScopeName(in.Scope)
	if err != nil {
		return value.GrantRequest{}, err
	}
	mode, err := value.NewGrantMode(in.Mode)
	return value.GrantRequest{API: api, Scope: scope, Mode: mode}, err
}

type ssoSpec struct {
	ClientType                           string
	RedirectURIs, PostLogoutRedirectURIs []string
}

func ssoValuesOf(in ssoSpec) (value.SSOValues, error) {
	clientType, err := value.NewClientType(in.ClientType)
	if err != nil {
		return value.SSOValues{}, err
	}
	redirect, err := value.NewRedirectURIs(in.RedirectURIs)
	if err != nil {
		return value.SSOValues{}, err
	}
	postLogout, err := value.NewPostLogoutRedirectURIs(in.PostLogoutRedirectURIs)
	return value.SSOValues{ClientType: clientType, RedirectURIs: redirect, PostLogoutRedirectURIs: postLogout}, err
}

type ssoChangeSpec struct {
	ClientType                           *string
	RedirectURIs, PostLogoutRedirectURIs *[]string
}

func ssoChangeOf(in ssoChangeSpec) (value.SSOChange, error) {
	var out value.SSOChange
	if in.ClientType != nil {
		t, err := value.NewClientType(*in.ClientType)
		if err != nil {
			return value.SSOChange{}, err
		}
		out.ClientType = &t
	}
	if in.RedirectURIs != nil {
		uris, err := value.NewRedirectURIs(*in.RedirectURIs)
		if err != nil {
			return value.SSOChange{}, err
		}
		out.RedirectURIs = &uris
	}
	if in.PostLogoutRedirectURIs != nil {
		uris, err := value.NewPostLogoutRedirectURIs(*in.PostLogoutRedirectURIs)
		if err != nil {
			return value.SSOChange{}, err
		}
		out.PostLogoutRedirectURIs = &uris
	}
	return out, nil
}
