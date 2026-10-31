package value

import (
	"errors"
	"fmt"
)

// Kind は、値が正しくない理由。
type Kind string

const (
	KindMissing  Kind = "missing"   // 値がない
	KindTooShort Kind = "too_short" // 文字数が足りない
	KindTooLong  Kind = "too_long"  // 文字数が多すぎる
	KindInvalid  Kind = "invalid"   // 形式が正しくない
)

// Violation は、1 つの値が正しくないこと。値オブジェクトを作る関数が返す。
type Violation struct {
	Kind Kind
	Min  int // KindTooShort のときの下限
	Max  int // KindTooLong のときの上限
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

// FieldViolation は、項目名つきの Violation。
type FieldViolation struct {
	Field string
	Violation
}

// ValidationError は、正しくない値の一覧（入力の誤り）。
type ValidationError struct {
	Fields []FieldViolation
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("正しくない値があります: %v", e.Fields)
}

// Violations は、複数の値を確かめて、正しくないものを集める。
type Violations struct {
	fields []FieldViolation
}

// Add は、err が Violation なら field の違反として記録する。
func (v *Violations) Add(field string, err error) {
	var vi *Violation
	if errors.As(err, &vi) {
		v.fields = append(v.fields, FieldViolation{Field: field, Violation: *vi})
	}
}

// Err は、違反があれば ValidationError を、なければ nil を返す。
func (v *Violations) Err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: v.fields}
}

// Required は、未入力（nil）なら KindMissing の Violation を返す。
func Required(s *string) (string, error) {
	if s == nil {
		return "", &Violation{Kind: KindMissing}
	}
	return *s, nil
}
