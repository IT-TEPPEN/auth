package value

import (
	"errors"
	"fmt"
)

type Kind string

const (
	KindMissing  Kind = "missing"
	KindTooShort Kind = "too_short"
	KindTooLong  Kind = "too_long"
	KindInvalid  Kind = "invalid"
)

// Violation is returned by value object constructors.
type Violation struct {
	Kind Kind
	Min  int // set for KindTooShort
	Max  int // set for KindTooLong
}

func (v *Violation) Error() string {
	switch v.Kind {
	case KindTooShort:
		return fmt.Sprintf("%d文字以上にしてください", v.Min)
	case KindTooLong:
		return fmt.Sprintf("%d文字以内にしてください", v.Max)
	case KindMissing:
		return "値がありません"
	default:
		return "形式が正しくありません"
	}
}

type FieldViolation struct {
	Field string
	Violation
}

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
	var vi *Violation
	if errors.As(err, &vi) {
		v.fields = append(v.fields, FieldViolation{Field: field, Violation: *vi})
	}
}

func (v *Violations) Err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: v.fields}
}

func Required(s *string) (string, error) {
	if s == nil {
		return "", &Violation{Kind: KindMissing}
	}
	return *s, nil
}
