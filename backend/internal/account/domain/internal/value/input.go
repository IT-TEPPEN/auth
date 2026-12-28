package value

import "github.com/IT-TEPPEN/auth/internal/platform/validation"

// Validation that spans several values. Field names and error order are part of the API answer.

// ValidateSignUp reports errors for both fields together.
func ValidateSignUp(email, password string) (Email, Password, error) {
	var v validation.Violations
	e, err := NewEmail(email)
	v.Add("email", err)
	p, err := NewPassword(password)
	v.Add("password", err)
	return e, p, v.Err()
}

func ValidateNewPassword(s *string) (Password, error) {
	var v validation.Violations
	raw, err := Required(s)
	v.Add("password", err)
	if err == nil {
		var p Password
		p, err = NewPassword(raw)
		v.Add("password", err)
		if err == nil {
			return p, nil
		}
	}
	return Password{}, v.Err()
}

func Required(s *string) (string, error) {
	if s == nil {
		return "", &validation.Violation{Kind: validation.KindMissing}
	}
	return *s, nil
}
