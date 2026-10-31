package model

import "github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"

// 入力の確かめ方のうち、複数の値にまたがるもの（項目名と、確かめる順番）。
// 項目名とエラーの順番は Python 版と同じにしている。

// ValidateSignUp は、サインアップのメールアドレスとパスワードを確かめる（両方の誤りをまとめて返す）。
func ValidateSignUp(email, password string) (value.Email, value.Password, error) {
	var v value.Violations
	e, err := value.NewEmail(email)
	v.Add("email", err)
	p, err := value.NewPassword(password)
	v.Add("password", err)
	return e, p, v.Err()
}

// NewUserInput は、管理者がユーザーを作るときの入力（未入力は nil）。
type NewUserInput struct {
	Email *string
	ProfileInput
}

// ValidateNewUser は、管理者が作るユーザーの入力を確かめる。
// メールアドレスが正しくなければ、ユーザー情報は確かめずにそのエラーだけを返す。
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

// ValidateNewPassword は、新しいパスワード（再設定・変更）を確かめる。未入力は nil。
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
