package model

import (
	"slices"
	"sort"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// Hierarchy is the aggregate root: every organization that is not deleted, as one tree
// (with several top-level organizations). Its rules span the tree, so they are kept here:
//
//   - an organization is top-level or has exactly one parent that exists
//   - siblings (top-level organizations included) never share a name
//   - only an organization without children can be removed
//
// There is a single hierarchy, so it has no ID of its own (see ADR-009).
type Hierarchy struct {
	byID     map[value.ID]*Organization
	topLevel []*Organization

	events []Event
}

func NewHierarchy() *Hierarchy {
	return &Hierarchy{byID: map[value.ID]*Organization{}}
}

// Snapshot is the persisted form of an organization.
type Snapshot struct {
	ID       int64
	Name     string
	ParentID *int64
}

// RestoreHierarchy rebuilds the tree from saved organizations. An organization whose parent is
// not among them is treated as top-level. Restore... skips validation; only this context's
// domain and infra may call it (checked by archtest).
func RestoreHierarchy(saved []Snapshot) *Hierarchy {
	h := NewHierarchy()
	for _, s := range saved {
		id := value.RestoreID(s.ID)
		h.byID[id] = &Organization{id: id, name: value.RestoreName(s.Name)}
	}
	for _, s := range saved {
		o := h.byID[value.RestoreID(s.ID)]
		if s.ParentID != nil {
			if p, ok := h.byID[value.RestoreID(*s.ParentID)]; ok {
				h.link(p, o)
				continue
			}
		}
		h.topLevel = append(h.topLevel, o)
	}
	h.sortChildren()
	return h
}

// Add puts a new organization under parent (nil: top level).
func (h *Hierarchy) Add(id value.ID, name value.Name, parent *value.ID, by value.AccountID) (*Organization, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if name.IsZero() {
		return nil, validation.NewError("name", validation.Violation{Kind: validation.KindTooShort, Min: value.NameMinLength})
	}
	siblings := h.topLevel
	var p *Organization
	if parent != nil {
		var ok bool
		if p, ok = h.byID[*parent]; !ok {
			return nil, ErrParentNotFound
		}
		siblings = p.children
	}
	for _, s := range siblings {
		if s.name == name {
			return nil, ErrDuplicateName
		}
	}
	o := &Organization{id: id, name: name}
	h.byID[id] = o
	if p != nil {
		h.link(p, o)
	} else {
		h.topLevel = append(h.topLevel, o)
	}
	h.events = append(h.events, OrganizationAdded{By: by, Organization: id, Name: name, Parent: o.ParentID()})
	return o, nil
}

// Remove takes an organization without children out of the hierarchy.
func (h *Hierarchy) Remove(id value.ID, by value.AccountID) error {
	o, ok := h.byID[id]
	if !ok {
		return ErrNotFound
	}
	if len(o.children) > 0 {
		return ErrHasChildren
	}
	if o.parent != nil {
		o.parent.children = without(o.parent.children, o)
	} else {
		h.topLevel = without(h.topLevel, o)
	}
	delete(h.byID, id)
	h.events = append(h.events, OrganizationRemoved{By: by, Organization: id, Name: o.name})
	return nil
}

// Find returns nil if the organization is not in the hierarchy (unknown or deleted).
func (h *Hierarchy) Find(id value.ID) *Organization { return h.byID[id] }

// All returns every organization, ordered by ID.
func (h *Hierarchy) All() []*Organization {
	all := make([]*Organization, 0, len(h.byID))
	for _, o := range h.byID {
		all = append(all, o)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].id.Int64() < all[j].id.Int64() })
	return all
}

// Path returns the organizations from the top level down to id.
func (h *Hierarchy) Path(id value.ID) ([]*Organization, error) {
	o, ok := h.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	var path []*Organization
	for n := o; n != nil; n = n.parent {
		path = append([]*Organization{n}, path...)
	}
	return path, nil
}

// Subtree returns id and every organization below it, level by level.
func (h *Hierarchy) Subtree(id value.ID) ([]*Organization, error) {
	o, ok := h.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	out := []*Organization{o}
	for i := 0; i < len(out); i++ {
		out = append(out, out[i].children...)
	}
	return out, nil
}

// FullName is the names from the top level down to id, joined by spaces.
func (h *Hierarchy) FullName(id value.ID) (string, error) {
	path, err := h.Path(id)
	if err != nil {
		return "", err
	}
	names := make([]string, len(path))
	for i, o := range path {
		names[i] = o.name.String()
	}
	return strings.Join(names, " "), nil
}

// Events are the changes made since the hierarchy was created or restored.
func (h *Hierarchy) Events() []Event { return slices.Clone(h.events) }

func (h *Hierarchy) link(parent, child *Organization) {
	child.parent = parent
	parent.children = append(parent.children, child)
}

func (h *Hierarchy) sortChildren() {
	byID := func(s []*Organization) {
		sort.Slice(s, func(i, j int) bool { return s[i].id.Int64() < s[j].id.Int64() })
	}
	byID(h.topLevel)
	for _, o := range h.byID {
		byID(o.children)
	}
}

func without(s []*Organization, o *Organization) []*Organization {
	out := s[:0:0]
	for _, x := range s {
		if x != o {
			out = append(out, x)
		}
	}
	return out
}
