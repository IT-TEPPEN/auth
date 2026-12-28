package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// validateGroup reports every violation at once, named after the request's fields.
func validateGroup(name, description string) (domain.GroupValues, error) {
	var v validation.Violations
	var out domain.GroupValues
	var err error
	out.Name, err = domain.NewGroupName(name)
	v.Add("name", err)
	out.Description, err = domain.NewDescription(description)
	v.Add("description", err)
	if err := v.Err(); err != nil {
		return domain.GroupValues{}, err
	}
	return out, nil
}

// validateGroupChange checks only the fields that are not nil, as validateGroup does.
func validateGroupChange(name, description *string) (domain.GroupChange, error) {
	var v validation.Violations
	var out domain.GroupChange
	if name != nil {
		n, err := domain.NewGroupName(*name)
		v.Add("name", err)
		out.Name = &n
	}
	if description != nil {
		d, err := domain.NewDescription(*description)
		v.Add("description", err)
		out.Description = &d
	}
	if err := v.Err(); err != nil {
		return domain.GroupChange{}, err
	}
	return out, nil
}
