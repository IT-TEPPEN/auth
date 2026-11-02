package value

import (
	"errors"
	"reflect"
	"testing"
)

func TestNewProfileCollectsAllViolations(t *testing.T) {
	long, empty, phs := "123456789012", "", "12"
	_, err := NewProfile(ProfileInput{EmployeeNum: &long, LastName: &empty, PhsNumber: &phs})

	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v", err)
	}
	want := []FieldViolation{
		{Field: "employee_num", Violation: Violation{Kind: KindTooLong, Max: 11}},
		{Field: "last_name", Violation: Violation{Kind: KindTooShort, Min: 1}},
		{Field: "first_name", Violation: Violation{Kind: KindMissing}},
		{Field: "phs_number", Violation: Violation{Kind: KindTooShort, Min: 4}},
	}
	if !reflect.DeepEqual(ve.Fields, want) {
		t.Errorf("got %+v", ve.Fields)
	}
}

func TestValidateNewUserChecksEmailFirst(t *testing.T) {
	bad, empty := "not-an-email", ""
	_, _, err := ValidateNewUser(NewUserInput{Email: &bad, ProfileInput: ProfileInput{LastName: &empty}})

	// As in the Python version, profile errors are not reported when the email is invalid.
	var ve *ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) != 1 || ve.Fields[0].Field != "email" || ve.Fields[0].Kind != KindInvalid {
		t.Errorf("err = %v", err)
	}
	if _, _, err := ValidateNewUser(NewUserInput{}); !errors.As(err, &ve) || ve.Fields[0].Kind != KindMissing {
		t.Errorf("未入力: err = %v", err)
	}
}

func TestValidateSignUpCollectsBoth(t *testing.T) {
	_, _, err := ValidateSignUp("not-an-email", "short")
	var ve *ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) != 2 || ve.Fields[0].Field != "email" || ve.Fields[1].Field != "password" {
		t.Errorf("err = %v", err)
	}
}

func TestValidateNewPasswordUsesPasswordField(t *testing.T) {
	short := "short"
	var ve *ValidationError
	if _, err := ValidateNewPassword(&short); !errors.As(err, &ve) || ve.Fields[0].Field != "password" || ve.Fields[0].Kind != KindTooShort {
		t.Errorf("短い: err = %v", err)
	}
	if _, err := ValidateNewPassword(nil); !errors.As(err, &ve) || ve.Fields[0].Kind != KindMissing {
		t.Errorf("未入力: err = %v", err)
	}
}
