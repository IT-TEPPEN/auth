package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// validateGrant returns a *validation.Error with every violation of the fields' forms. The API is
// not looked up here.
func validateGrant(apiID, scope, mode string) (domain.GrantRequest, error) {
	var v validation.Violations
	var out domain.GrantRequest
	var err error
	out.API, err = domain.NewAPIID(apiID)
	if err != nil {
		v.Add("api_id", &validation.Violation{Kind: validation.KindInvalidFormat})
	}
	out.Scope, err = domain.NewScopeName(scope)
	v.Add("scope", err)
	out.Mode, err = domain.NewGrantMode(mode)
	v.Add("mode", err)
	if err := v.Err(); err != nil {
		return domain.GrantRequest{}, err
	}
	return out, nil
}
