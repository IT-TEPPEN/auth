package model

import "github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"

// Validation that spans several values. Field names and error order match the Python version.

// ValidateSignUp reports errors for both fields together.
func ValidateSignUp(email, password string) (value.Email, value.Password, error) {
	var v value.Violations
	e, err := value.NewEmail(email)
	v.Add("email", err)
	p, err := value.NewPassword(password)
	v.Add("password", err)
	return e, p, v.Err()
}

type NewUserInput struct {
	Email *string
	ProfileInput
}

// ValidateNewUser does not check the profile when the email is invalid (as the Python version).
func ValidateNewUser(in NewUserInput) (value.Email, *Profile, error) {
	var v value.Violations
	raw, err := value.Required(in.Email)
	v.Add("email", err)
	var email value.Email
	if err == nil {
		email, err = value.NewEmail(raw)
		v.Add("email", err)
	}
	if err := v.Err(); err != nil {
		return value.Email{}, nil, err
	}
	profile, err := NewProfile(in.ProfileInput)
	if err != nil {
		return value.Email{}, nil, err
	}
	return email, profile, nil
}

func ValidateNewPassword(s *string) (value.Password, error) {
	var v value.Violations
	raw, err := value.Required(s)
	v.Add("password", err)
	if err == nil {
		var p value.Password
		p, err = value.NewPassword(raw)
		v.Add("password", err)
		if err == nil {
			return p, nil
		}
	}
	return value.Password{}, v.Err()
}
