package usecase

import (
	"errors"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

func TestValidateGroupListsEveryViolation(t *testing.T) {
	_, err := validateGroup("", strings.Repeat("あ", 501))
	var invalid *validation.Error
	if !errors.As(err, &invalid) || len(invalid.Fields) != 2 ||
		invalid.Fields[0].Field != "name" || invalid.Fields[0].Kind != validation.KindTooShort ||
		invalid.Fields[1].Field != "description" || invalid.Fields[1].Kind != validation.KindTooLong || invalid.Fields[1].Max != 500 {
		t.Errorf("err = %v", err)
	}
	if _, err := validateGroup(strings.Repeat("あ", 100), ""); err != nil {
		t.Errorf("longest name: %v", err)
	}
}

func TestValidateGroupChangeChecksOnlyWhatIsSent(t *testing.T) {
	empty := ""
	change, err := validateGroupChange(nil, &empty)
	if err != nil || change.Name != nil || change.Description == nil || change.Description.String() != "" {
		t.Errorf("change = %+v, err = %v", change, err)
	}
	if _, err := validateGroupChange(&empty, nil); err == nil {
		t.Error("an empty name was accepted")
	}
}
