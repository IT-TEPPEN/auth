// Package model holds the organization entities. It may import only value.
package model

import (
	"errors"

	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

var (
	ErrParentNotFound = errors.New("親組織が存在しません")
	ErrDuplicateName  = errors.New("同じ名前の組織が既に存在します")
	ErrHasChildren    = errors.New("子組織が存在します")
)

type Organization struct {
	id     value.ID
	name   value.Name
	parent *value.ID // nil for a top-level organization
}

func NewOrganization(id value.ID, name value.Name, parent *value.ID) (*Organization, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if name.IsZero() {
		return nil, &value.ValidationError{Field: "name", Kind: value.KindTooShort, Limit: value.NameMinLength}
	}
	if parent != nil && parent.IsZero() {
		return nil, value.ErrInvalidID
	}
	return &Organization{id: id, name: name, parent: parent}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreOrganization(id value.ID, name value.Name, parent *value.ID) *Organization {
	return &Organization{id: id, name: name, parent: parent}
}

func (o *Organization) ID() value.ID { return o.id }

func (o *Organization) Name() value.Name { return o.name }

func (o *Organization) Parent() *value.ID { return o.parent }

func (o *Organization) IsSiblingOf(other *Organization) bool {
	switch {
	case o.parent == nil || other.parent == nil:
		return o.parent == nil && other.parent == nil
	default:
		return *o.parent == *other.parent
	}
}
