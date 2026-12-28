package usecase

import (
	"strconv"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// ScopeInput is a scope of an API as an owner of its app enters it.
type ScopeInput struct {
	Name        string
	Description string
	GrantPolicy string // after_approval if empty
}

// validateAPI checks every field and returns all violations at once, named after the request's
// fields.
func validateAPI(name, description string, scopes []ScopeInput) (domain.APIValues, error) {
	var v validation.Violations
	var out domain.APIValues
	var err error
	out.Name, err = domain.NewAPIName(name)
	v.Add("name", err)
	out.Description, err = domain.NewDescription(description)
	v.Add("description", err)
	out.Scopes = validateScopes(&v, scopes)
	if err := v.Err(); err != nil {
		return domain.APIValues{}, err
	}
	return out, nil
}

// validateAPIChange checks only the fields that are not nil, as validateAPI does.
func validateAPIChange(name, description *string, scopes *[]ScopeInput) (domain.APIChange, error) {
	var v validation.Violations
	var out domain.APIChange
	if name != nil {
		n, err := domain.NewAPIName(*name)
		v.Add("name", err)
		out.Name = &n
	}
	if description != nil {
		d, err := domain.NewDescription(*description)
		v.Add("description", err)
		out.Description = &d
	}
	if scopes != nil {
		s := validateScopes(&v, *scopes)
		out.Scopes = &s
	}
	if err := v.Err(); err != nil {
		return domain.APIChange{}, err
	}
	return out, nil
}

// validateScopes adds the violations of the scopes field to v. Scope names must not repeat.
func validateScopes(v *validation.Violations, in []ScopeInput) []domain.Scope {
	if len(in) > domain.MaxScopes {
		v.Add("scopes", &validation.Violation{Kind: validation.KindTooLong, Max: domain.MaxScopes})
	}
	scopes := make([]domain.Scope, 0, len(in))
	seen := map[string]bool{}
	for i, scope := range in {
		field := "scopes." + strconv.Itoa(i)
		name, nameErr := domain.NewScopeName(scope.Name)
		v.Add(field+".name", nameErr)
		if nameErr == nil && seen[scope.Name] {
			v.Add(field+".name", &validation.Violation{Kind: validation.KindDuplicate})
		}
		seen[scope.Name] = true
		description, descriptionErr := domain.NewDescription(scope.Description)
		v.Add(field+".description", descriptionErr)
		policy, policyErr := domain.NewGrantPolicy(scope.GrantPolicy)
		v.Add(field+".grant_policy", policyErr)
		scopes = append(scopes, domain.NewScope(name, description, policy))
	}
	return scopes
}
