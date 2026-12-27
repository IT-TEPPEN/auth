package value

import (
	"errors"
	"strings"
	"testing"
)

func TestGroupID(t *testing.T) {
	for _, s := range []string{"group-abcd1234", "group-ABCD1234", "group-a"} {
		if _, err := NewGroupID(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"", "group-", "group-" + strings.Repeat("a", 59), "api-abcd1234", "group-abcd-234"} {
		if _, err := NewGroupID(s); !errors.Is(err, ErrInvalidGroupID) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
}

func TestSystemUserID(t *testing.T) {
	if _, err := NewSystemUserID("sysuser-abcd1234"); err != nil {
		t.Error(err)
	}
	for _, s := range []string{"", "sysuser-ab/cd", strings.Repeat("a", 65), "sysuser abc"} {
		if _, err := NewSystemUserID(s); !errors.Is(err, ErrInvalidSystemUserID) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
}
