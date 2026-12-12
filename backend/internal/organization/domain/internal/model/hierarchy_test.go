package model

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

func id(n int64) value.ID { return value.RestoreID(n) }

func ptr(n int64) *value.ID { v := id(n); return &v }

func name(s string) value.Name { return value.RestoreName(s) }

var by, _ = value.NewAccountID(9)

func ids(orgs []*Organization) string {
	out := make([]int64, len(orgs))
	for i, o := range orgs {
		out[i] = o.ID().Int64()
	}
	return fmt.Sprint(out)
}

// tree: 1 部 ─┬─ 2 課A ── 4 チーム
//
//	      └─ 3 課B
//	5 別の部
func tree() *Hierarchy {
	p := func(n int64) *int64 { return &n }
	return RestoreHierarchy([]Snapshot{
		{ID: 4, Name: "チーム", ParentID: p(2)},
		{ID: 1, Name: "部"},
		{ID: 3, Name: "課B", ParentID: p(1)},
		{ID: 2, Name: "課A", ParentID: p(1)},
		{ID: 5, Name: "別の部"},
	})
}

func TestNavigation(t *testing.T) {
	h := tree()
	if got := ids(h.All()); got != "[1 2 3 4 5]" {
		t.Errorf("All = %s", got)
	}
	path, _ := h.Path(id(4))
	if got := ids(path); got != "[1 2 4]" {
		t.Errorf("Path = %s", got)
	}
	sub, _ := h.Subtree(id(1))
	if got := ids(sub); got != "[1 2 3 4]" {
		t.Errorf("Subtree = %s", got)
	}
	if full, _ := h.FullName(id(4)); full != "部 課A チーム" {
		t.Errorf("FullName = %q", full)
	}
	if p := h.Find(id(4)).ParentID(); p == nil || *p != id(2) {
		t.Errorf("ParentID = %v", p)
	}
	for _, f := range []func(value.ID) ([]*Organization, error){h.Path, h.Subtree} {
		if _, err := f(id(99)); !errors.Is(err, ErrNotFound) {
			t.Errorf("unknown: %v", err)
		}
	}
}

func TestAdd(t *testing.T) {
	cases := []struct {
		name   string
		org    string
		parent *value.ID
		want   error
	}{
		{"new top level", "第三の部", nil, nil},
		{"duplicate top level", "部", nil, ErrDuplicateName},
		{"duplicate sibling", "課A", ptr(1), ErrDuplicateName},
		{"same name under another parent", "課A", ptr(5), nil},
		{"top level named like a child", "課A", nil, nil},
		{"missing parent", "x", ptr(99), ErrParentNotFound},
	}
	for _, c := range cases {
		h := tree()
		o, err := h.Add(id(10), name(c.org), c.parent, by)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
			continue
		}
		events := h.Events()
		if c.want == nil && (h.Find(id(10)) != o ||
			!reflect.DeepEqual(events, []Event{OrganizationAdded{By: by, Organization: id(10), Name: name(c.org), Parent: c.parent}})) {
			t.Errorf("%s: not added: %+v", c.name, events)
		}
		if c.want != nil && len(events) != 0 {
			t.Errorf("%s: a failed Add was recorded", c.name)
		}
	}
	h := tree()
	if _, err := h.Add(value.ID{}, name("x"), nil, by); !errors.Is(err, value.ErrInvalidID) {
		t.Errorf("zero ID: %v", err)
	}
}

func TestRemove(t *testing.T) {
	h := tree()
	if err := h.Remove(id(2), by); !errors.Is(err, ErrHasChildren) {
		t.Fatalf("with a child: %v", err)
	}
	if err := h.Remove(id(4), by); err != nil {
		t.Fatal(err)
	}
	if err := h.Remove(id(2), by); err != nil {
		t.Errorf("after its child was removed: %v", err)
	}
	if err := h.Remove(id(2), by); !errors.Is(err, ErrNotFound) {
		t.Errorf("twice: %v", err)
	}
	sub, _ := h.Subtree(id(1))
	if got := ids(sub); got != "[1 3]" {
		t.Errorf("Subtree after removal = %s", got)
	}
	// A removed organization frees its name for a new sibling.
	if _, err := h.Add(id(10), name("課A"), ptr(1), by); err != nil {
		t.Errorf("reusing a removed name: %v", err)
	}
	want := []Event{
		OrganizationRemoved{By: by, Organization: id(4), Name: name("チーム")},
		OrganizationRemoved{By: by, Organization: id(2), Name: name("課A")},
		OrganizationAdded{By: by, Organization: id(10), Name: name("課A"), Parent: ptr(1)},
	}
	if got := h.Events(); !reflect.DeepEqual(got, want) {
		t.Errorf("events = %+v", got)
	}
	if got := tree().Events(); len(got) != 0 {
		t.Errorf("restored hierarchy has events: %+v", got)
	}
}
