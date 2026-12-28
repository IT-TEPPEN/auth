// Package validation says what is wrong with the input values of a request (ADR-008 §6). Which values
// are allowed is each context's own; it does no I/O, so domain and app may import it (ADR-007).
package validation

import (
	"errors"
	"fmt"
)

type Kind string

const (
	KindMissing       Kind = "missing"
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

// FieldViolation names the request field, nested ones with dots (scopes.0.name).
type FieldViolation struct {
	Field string
	Violation
}

// Error holds every violation of one input.
type Error struct {
	Fields []FieldViolation
}

func (e *Error) Error() string { return fmt.Sprintf("正しくない値があります: %v", e.Fields) }

// NewError is the error of an input with one violation.
func NewError(field string, v Violation) *Error {
	return &Error{Fields: []FieldViolation{{Field: field, Violation: v}}}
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
	var invalid *Error
	if errors.As(err, &invalid) {
		v.fields = append(v.fields, invalid.Fields...)
	}
}

// Err is an *Error with every violation recorded, or nil if there is none.
func (v *Violations) Err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &Error{Fields: v.fields}
}
