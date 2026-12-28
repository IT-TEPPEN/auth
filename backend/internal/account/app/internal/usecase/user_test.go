package usecase

import (
	"errors"
	"reflect"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

func TestValidateProfileCollectsAllViolations(t *testing.T) {
	long, empty, phs := "123456789012", "", "12"
	_, err := validateProfile(ProfileInput{EmployeeNum: &long, LastName: &empty, PhsNumber: &phs})

	var ve *validation.Error
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v", err)
	}
	want := []validation.FieldViolation{
		{Field: "employee_num", Violation: validation.Violation{Kind: validation.KindTooLong, Max: 11}},
		{Field: "last_name", Violation: validation.Violation{Kind: validation.KindTooShort, Min: 1}},
		{Field: "first_name", Violation: validation.Violation{Kind: validation.KindMissing}},
		{Field: "phs_number", Violation: validation.Violation{Kind: validation.KindTooShort, Min: 4}},
	}
	if !reflect.DeepEqual(ve.Fields, want) {
		t.Errorf("got %+v", ve.Fields)
	}
}

func TestValidateNewUserChecksEmailFirst(t *testing.T) {
	bad, empty := "not-an-email", ""
	_, _, err := validateNewUser(CreateUserInput{Email: &bad, ProfileInput: ProfileInput{LastName: &empty}})

	// Profile errors are not reported when the email is invalid (ADR-008).
	var ve *validation.Error
	if !errors.As(err, &ve) || len(ve.Fields) != 1 || ve.Fields[0].Field != "email" || ve.Fields[0].Kind != validation.KindInvalidFormat {
		t.Errorf("err = %v", err)
	}
	if _, _, err := validateNewUser(CreateUserInput{}); !errors.As(err, &ve) || ve.Fields[0].Kind != validation.KindMissing {
		t.Errorf("未入力: err = %v", err)
	}
}
