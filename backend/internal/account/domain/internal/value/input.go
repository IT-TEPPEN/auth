package value

// Validation that spans several values. Field names and error order are part of the API answer.

// ValidateSignUp reports errors for both fields together.
func ValidateSignUp(email, password string) (Email, Password, error) {
	var v Violations
	e, err := NewEmail(email)
	v.Add("email", err)
	p, err := NewPassword(password)
	v.Add("password", err)
	return e, p, v.Err()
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
