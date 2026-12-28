package value

import (
	"errors"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

func TestNewName(t *testing.T) {
	var ve *validation.Error
	if _, err := NewName(""); !errors.As(err, &ve) || ve.Fields[0].Kind != validation.KindTooShort || ve.Fields[0].Field != "name" || ve.Fields[0].Min != 1 {
		t.Errorf("empty: %v", err)
	}
	if _, err := NewName(strings.Repeat("あ", 51)); !errors.As(err, &ve) || ve.Fields[0].Kind != validation.KindTooLong || ve.Fields[0].Max != 50 {
		t.Errorf("51: %v", err)
	}
	if n, err := NewName(strings.Repeat("あ", 50)); err != nil || n.String() != strings.Repeat("あ", 50) {
		t.Errorf("50: %v", err)
	}
}

func TestNewID(t *testing.T) {
	if _, err := NewID(0); !errors.Is(err, ErrInvalidID) {
		t.Errorf("0: %v", err)
	}
	if id, err := NewID(3); err != nil || id.Int64() != 3 || id.IsZero() {
		t.Errorf("3: %v", err)
	}
}
