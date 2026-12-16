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

func TestValidateGroupListsEveryViolation(t *testing.T) {
	_, err := ValidateGroup(GroupInput{Name: "", Description: strings.Repeat("あ", DescriptionMaxLength+1)})
	var invalid *ValidationError
	if !errors.As(err, &invalid) || len(invalid.Fields) != 2 ||
		invalid.Fields[0].Field != "name" || invalid.Fields[0].Kind != KindTooShort ||
		invalid.Fields[1].Field != "description" || invalid.Fields[1].Kind != KindTooLong || invalid.Fields[1].Max != DescriptionMaxLength {
		t.Errorf("err = %v", err)
	}
	if _, err := ValidateGroup(GroupInput{Name: strings.Repeat("あ", GroupNameMaxLength)}); err != nil {
		t.Errorf("longest name: %v", err)
	}
}

func TestValidateGroupChangeChecksOnlyWhatIsSent(t *testing.T) {
	empty := ""
	change, err := ValidateGroupChange(GroupChangeInput{Description: &empty})
	if err != nil || change.Name != nil || change.Description == nil || change.Description.String() != "" {
		t.Errorf("change = %+v, err = %v", change, err)
	}
	if _, err := ValidateGroupChange(GroupChangeInput{Name: &empty}); err == nil {
		t.Error("an empty name was accepted")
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
