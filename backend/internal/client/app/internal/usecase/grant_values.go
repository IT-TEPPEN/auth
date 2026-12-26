package usecase

import "github.com/IT-TEPPEN/auth/internal/client/domain"

// validateGrant returns a *ValidationError with every violation of the fields' forms. The API is
// not looked up here.
func validateGrant(apiID, scope, mode string) (domain.GrantRequest, error) {
	var v domain.Violations
	var out domain.GrantRequest
	var err error
	out.API, err = domain.NewAPIID(apiID)
	if err != nil {
		v.Add("api_id", &domain.Violation{Kind: domain.KindInvalidFormat})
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
