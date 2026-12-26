package value

import (
	"errors"
	"testing"
)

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
