package validation

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestViolationsCollectEveryField(t *testing.T) {
	var nested Violations
	nested.Add("tags.0", &Violation{Kind: KindDuplicate})

	var v Violations
	v.Add("name", fmt.Errorf("wrapped: %w", &Violation{Kind: KindTooLong, Max: 5}))
	v.Add("other", errors.New("not a violation"))
	v.Add("fine", nil)
	v.AddAll(nested.Err())
	v.AddAll(nil)

	var invalid *Error
	if err := v.Err(); !errors.As(err, &invalid) {
		t.Fatalf("got %v", err)
	}
	want := []FieldViolation{
		{Field: "name", Violation: Violation{Kind: KindTooLong, Max: 5}},
		{Field: "tags.0", Violation: Violation{Kind: KindDuplicate}},
	}
	if !slices.Equal(invalid.Fields, want) {
		t.Errorf("got %v, want %v", invalid.Fields, want)
	}
}

func TestNoViolationIsNoError(t *testing.T) {
	var v Violations
	v.Add("name", nil)
	if err := v.Err(); err != nil {
		t.Errorf("got %v", err)
	}
}
