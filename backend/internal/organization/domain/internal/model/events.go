package model

import "github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"

// Event is a change to the hierarchy. The repository saves the change from it.
type Event interface{ organizationEvent() }

type OrganizationAdded struct {
	By           value.AccountID
	Organization value.ID
	Name         value.Name
	// Parent is nil for a top-level organization.
	Parent *value.ID
}

type OrganizationRemoved struct {
	By           value.AccountID
	Organization value.ID
	Name         value.Name
}

func (OrganizationAdded) organizationEvent()   {}
func (OrganizationRemoved) organizationEvent() {}
