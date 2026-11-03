package policy

import (
	"errors"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

func org(id int64, name string, parent int64) *model.Organization {
	var p *value.ID
	if parent != 0 {
		v := value.RestoreID(parent)
		p = &v
	}
	return model.RestoreOrganization(value.RestoreID(id), value.RestoreName(name), p)
}

func TestCheckAddition(t *testing.T) {
	existing := []*model.Organization{org(1, "部", 0), org(2, "課", 1)}
	cases := []struct {
		name string
		o    *model.Organization
		want error
	}{
		{"new top level", org(3, "別の部", 0), nil},
		{"duplicate top level", org(3, "部", 0), model.ErrDuplicateName},
		{"duplicate sibling", org(3, "課", 1), model.ErrDuplicateName},
		{"same name, other parent", org(3, "課", 2), nil},
		{"top level named like a child", org(3, "課", 0), nil},
		{"missing parent", org(3, "課", 99), model.ErrParentNotFound},
	}
	for _, c := range cases {
		if err := CheckAddition(existing, c.o); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestCheckRemoval(t *testing.T) {
	if err := CheckRemoval([]*model.Organization{org(1, "部", 0)}); err != nil {
		t.Errorf("leaf: %v", err)
	}
	if err := CheckRemoval([]*model.Organization{org(1, "部", 0), org(2, "課", 1)}); !errors.Is(err, model.ErrHasChildren) {
		t.Errorf("with child: %v", err)
	}
}
