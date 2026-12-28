package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// validateSSO checks every field and returns all violations at once, named after the request's
// fields.
func validateSSO(clientType string, redirectURIs, postLogoutRedirectURIs []string) (domain.SSOValues, error) {
	var v validation.Violations
	var out domain.SSOValues
	var err error
	out.ClientType, err = domain.NewClientType(clientType)
	v.Add("client_type", err)
	out.RedirectURIs, err = domain.NewRedirectURIs(redirectURIs)
	v.AddAll(err)
	out.PostLogoutRedirectURIs, err = domain.NewPostLogoutRedirectURIs(postLogoutRedirectURIs)
	v.AddAll(err)
	if err := v.Err(); err != nil {
		return domain.SSOValues{}, err
	}
	return out, nil
}

// validateSSOChange checks only the fields that are not nil, as validateSSO does. A list replaces
// the whole list.
func validateSSOChange(clientType *string, redirectURIs, postLogoutRedirectURIs *[]string) (domain.SSOChange, error) {
	var v validation.Violations
	var out domain.SSOChange
	if clientType != nil {
		t, err := domain.NewClientType(*clientType)
		v.Add("client_type", err)
		out.ClientType = &t
	}
	if redirectURIs != nil {
		uris, err := domain.NewRedirectURIs(*redirectURIs)
		v.AddAll(err)
		out.RedirectURIs = &uris
	}
	if postLogoutRedirectURIs != nil {
		uris, err := domain.NewPostLogoutRedirectURIs(*postLogoutRedirectURIs)
		v.AddAll(err)
		out.PostLogoutRedirectURIs = &uris
	}
	if err := v.Err(); err != nil {
		return domain.SSOChange{}, err
	}
	return out, nil
}
