// Package policy holds organization rules that span several organizations.
// It may import only value and model.
package policy

import "github.com/IT-TEPPEN/auth/internal/organization/domain/internal/model"

// CheckAddition checks a new organization against the existing (not deleted) ones:
// its parent must exist, and its siblings must not have the same name.
//
// The Python version compared a new top-level organization with every organization,
// whatever its parent; here only siblings are compared, as for child organizations.
func CheckAddition(existing []*model.Organization, o *model.Organization) error {
	parentFound := o.Parent() == nil
	for _, e := range existing {
		if o.Parent() != nil && e.ID() == *o.Parent() {
			parentFound = true
		}
		if e.IsSiblingOf(o) && e.Name() == o.Name() {
			return model.ErrDuplicateName
		}
	}
	if !parentFound {
		return model.ErrParentNotFound
	}
	return nil
}

// CheckRemoval checks that an organization has no children. descendants are the organization
// itself and all organizations below it that are not deleted.
func CheckRemoval(descendants []*model.Organization) error {
	if len(descendants) > 1 {
		return model.ErrHasChildren
	}
	return nil
}
