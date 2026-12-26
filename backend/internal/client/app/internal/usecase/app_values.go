package usecase

import "github.com/IT-TEPPEN/auth/internal/client/domain"

// validateApp checks every field and returns all violations at once, named after the request's fields.
func validateApp(name, description string) (domain.AppValues, error) {
	var v domain.Violations
	var out domain.AppValues
	var err error
	out.Name, err = domain.NewAppName(name)
	v.Add("name", err)
	out.Description, err = domain.NewDescription(description)
	v.Add("description", err)
	if err := v.Err(); err != nil {
		return domain.AppValues{}, err
	}
	return out, nil
}

// validateAppChange checks only the fields that are not nil, as validateApp does.
func validateAppChange(name, description *string) (domain.AppChange, error) {
	var v domain.Violations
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
	if err := v.Err(); err != nil {
		return domain.AppChange{}, err
	}
	return out, nil
}
