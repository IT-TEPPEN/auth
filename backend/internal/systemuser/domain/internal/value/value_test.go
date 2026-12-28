package value

import (
	"errors"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

func TestNewID(t *testing.T) {
	for _, s := range []string{"sysuser-abcD1234", "sysuser-99999999"} {
		if _, err := NewID(s); err != nil {
			t.Errorf("NewID(%q) = %v", s, err)
		}
	}
	for _, s := range []string{"", "sysuser-", "user-abcd1234", "sysuser-ab_cd", "sysuser-" + strings.Repeat("a", 57)} {
		if _, err := NewID(s); !errors.Is(err, ErrInvalidID) {
			t.Errorf("NewID(%q) = %v, want ErrInvalidID", s, err)
		}
	}
}

func TestNewName(t *testing.T) {
	var ve *validation.Error
	if _, err := NewName(""); !errors.As(err, &ve) || ve.Fields[0].Kind != validation.KindTooShort || ve.Fields[0].Field != "name" || ve.Fields[0].Min != 1 {
		t.Errorf("empty: %v", err)
	}
	if _, err := NewName(strings.Repeat("あ", 65)); !errors.As(err, &ve) || ve.Fields[0].Kind != validation.KindTooLong || ve.Fields[0].Max != 64 {
		t.Errorf("65 characters: %v", err)
	}
	if _, err := NewName(strings.Repeat("あ", 64)); err != nil {
		t.Errorf("64 characters: %v", err)
	}
}

func TestNewAppID(t *testing.T) {
	if id, err := NewAppID("app-abcd1234"); err != nil || id.String() != "app-abcd1234" {
		t.Errorf("NewAppID = %v, %v", id, err)
	}
	if _, err := NewAppID(""); !errors.Is(err, ErrInvalidAppID) {
		t.Errorf("empty: %v", err)
	}
}

func TestTriState(t *testing.T) {
	for _, c := range []struct {
		s       string
		yes, no bool
	}{{"true", true, false}, {"false", false, true}, {"all", true, true}} {
		ts, err := ParseTriState(c.s)
		if err != nil || ts.Matches(true) != c.yes || ts.Matches(false) != c.no {
			t.Errorf("%s: %v %v %v", c.s, err, ts.Matches(true), ts.Matches(false))
		}
	}
	if _, err := ParseTriState("1"); !errors.Is(err, ErrInvalidTriState) {
		t.Errorf("1: %v", err)
	}
}
