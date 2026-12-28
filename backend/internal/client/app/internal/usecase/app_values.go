package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// validateApp checks every field and returns all violations at once, named after the request's fields.
func validateApp(name, description, url string, schemes domain.Schemes) (domain.AppValues, error) {
	var v validation.Violations
	var out domain.AppValues
	var err error
	out.Name, err = domain.NewAppName(name)
	v.Add("name", err)
	out.Description, err = domain.NewDescription(description)
	v.Add("description", err)
	out.URL, err = domain.NewAppURL(url, schemes)
	v.Add("url", err)
	if err := v.Err(); err != nil {
		return domain.AppValues{}, err
	}
	return out, nil
}

// validateAppChange checks only the fields that are not nil, as validateApp does.
func validateAppChange(name, description, url *string, schemes domain.Schemes) (domain.AppChange, error) {
	var v validation.Violations
	var out domain.AppChange
	if name != nil {
		n, err := domain.NewAppName(*name)
		v.Add("name", err)
		out.Name = &n
	}
	if description != nil {
		d, err := domain.NewDescription(*description)
		v.Add("description", err)
		out.Description = &d
	}
	if url != nil {
		u, err := domain.NewAppURL(*url, schemes)
		v.Add("url", err)
		out.URL = &u
	}
	if err := v.Err(); err != nil {
		return domain.AppChange{}, err
	}
	return out, nil
}
