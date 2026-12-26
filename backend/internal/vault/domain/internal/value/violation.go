package value

import (
	"errors"
	"fmt"
)

// Kind is what is wrong with an input value.
type Kind string

const (
	KindTooShort      Kind = "too_short"
	KindTooLong       Kind = "too_long"
	KindInvalidFormat Kind = "invalid_format"
	// KindNotOneOf: the value is none of the values allowed.
	KindNotOneOf Kind = "not_one_of"
	// KindDuplicate: the same value appears twice in one input.
	KindDuplicate Kind = "duplicate"
)

// Violation is returned by value object constructors. It never carries the value, which may be a
// secret.
type Violation struct {
	Kind Kind
	Min  int // set for KindTooShort
	Max  int // set for KindTooLong
}

func (v *Violation) Error() string { return fmt.Sprintf("%s (min %d, max %d)", v.Kind, v.Min, v.Max) }

// FieldViolation names the request field, nested ones with dots (tags.0, secrets.password).
type FieldViolation struct {
	Field string
	Violation
}

// ValidationError holds every violation of one input (ADR-008 §6).
type ValidationError struct {
	Fields []FieldViolation
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("正しくない値があります: %v", e.Fields)
}

// Violations collects violations across several values.
type Violations struct {
	fields []FieldViolation
}

// Add records err only if it is a Violation.
func (v *Violations) Add(field string, err error) {
	var violation *Violation
	if errors.As(err, &violation) {
		v.fields = append(v.fields, FieldViolation{Field: field, Violation: *violation})
	}
}

// AddAll records the violations of a value that names its own fields.
func (v *Violations) AddAll(err error) {
	if validation, ok := err.(*ValidationError); ok {
		v.fields = append(v.fields, validation.Fields...)
	}
}

func (v *Violations) Err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: v.fields}
}
