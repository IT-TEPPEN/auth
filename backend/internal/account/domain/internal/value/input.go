package value

// Validation that spans several values. Field names and error order match the Python version.

// ValidateSignUp reports errors for both fields together.
func ValidateSignUp(email, password string) (Email, Password, error) {
	var v Violations
	e, err := NewEmail(email)
	v.Add("email", err)
	p, err := NewPassword(password)
	v.Add("password", err)
	return e, p, v.Err()
}

type NewUserInput struct {
	Email *string
	ProfileInput
}

// ValidateNewUser does not check the profile when the email is invalid (as the Python version).
func ValidateNewUser(in NewUserInput) (Email, *Profile, error) {
	var v Violations
	raw, err := Required(in.Email)
	v.Add("email", err)
	var email Email
	if err == nil {
		email, err = NewEmail(raw)
		v.Add("email", err)
	}
	if err := v.Err(); err != nil {
		return Email{}, nil, err
	}
	profile, err := NewProfile(in.ProfileInput)
	if err != nil {
		return Email{}, nil, err
	}
	return email, profile, nil
}

func ValidateNewPassword(s *string) (Password, error) {
	var v Violations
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
