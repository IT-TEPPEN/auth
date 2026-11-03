// Package model holds the organization hierarchy aggregate. It may import only value.
package model

import (
	"errors"

	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

var (
	ErrNotFound       = errors.New("組織が見つかりません")
	ErrParentNotFound = errors.New("親組織が存在しません")
	ErrDuplicateName  = errors.New("同じ名前の組織が既に存在します")
	ErrHasChildren    = errors.New("子組織が存在します")
)

// Organization is a node of the Hierarchy. Only the Hierarchy creates and links organizations,
// so a parent and its children always belong to the same tree.
type Organization struct {
	id       value.ID
	name     value.Name
	parent   *Organization // nil for a top-level organization
	children []*Organization
}

func (o *Organization) ID() value.ID { return o.id }

func (o *Organization) Name() value.Name { return o.name }

// ParentID returns nil for a top-level organization.
func (o *Organization) ParentID() *value.ID {
	if o.parent == nil {
		return nil
	}
	id := o.parent.id
	return &id
}

func (o *Organization) IsTopLevel() bool { return o.parent == nil }
