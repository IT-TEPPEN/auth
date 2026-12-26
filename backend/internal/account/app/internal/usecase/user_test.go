package usecase

import (
	"errors"
	"reflect"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
)

func TestValidateProfileCollectsAllViolations(t *testing.T) {
	long, empty, phs := "123456789012", "", "12"
	_, err := validateProfile(ProfileInput{EmployeeNum: &long, LastName: &empty, PhsNumber: &phs})

	var ve *domain.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v", err)
	}
	want := []domain.FieldViolation{
		{Field: "employee_num", Violation: domain.Violation{Kind: domain.KindTooLong, Max: 11}},
		{Field: "last_name", Violation: domain.Violation{Kind: domain.KindTooShort, Min: 1}},
		{Field: "first_name", Violation: domain.Violation{Kind: domain.KindMissing}},
		{Field: "phs_number", Violation: domain.Violation{Kind: domain.KindTooShort, Min: 4}},
	}
	if !reflect.DeepEqual(ve.Fields, want) {
		t.Errorf("got %+v", ve.Fields)
	}
}

func TestValidateNewUserChecksEmailFirst(t *testing.T) {
	bad, empty := "not-an-email", ""
	_, _, err := validateNewUser(CreateUserInput{Email: &bad, ProfileInput: ProfileInput{LastName: &empty}})

	// Profile errors are not reported when the email is invalid (ADR-008).
	var ve *domain.ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) != 1 || ve.Fields[0].Field != "email" || ve.Fields[0].Kind != domain.KindInvalid {
		t.Errorf("err = %v", err)
	}
	if _, _, err := validateNewUser(CreateUserInput{}); !errors.As(err, &ve) || ve.Fields[0].Kind != domain.KindMissing {
		t.Errorf("未入力: err = %v", err)
	}
}
