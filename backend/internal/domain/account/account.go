package account

import "time"

// Account はアカウント。サインインに使う情報と、任意のユーザー情報（Profile）を持つ。
type Account struct {
	ID            ID
	Email         Email
	EmailVerified bool
	PasswordHash  PasswordHash
	IsAdmin       bool
	Locked        bool
	LockedAt      *time.Time
	Profile       *Profile // サインアップしただけの間は nil
}

// Profile はユーザー情報（社員番号・氏名など）。
type Profile struct {
	EmployeeNum EmployeeNum
	LastName    PersonName
	FirstName   PersonName
	PhsNumber   *PhsNumber
}

// ProfileInput は、Profile を作るための値（未入力は nil）。
type ProfileInput struct {
	EmployeeNum *string
	LastName    *string
	FirstName   *string
	PhsNumber   *string // 任意
}

// NewProfile はユーザー情報を確かめて作る。正しくない値はまとめて ValidationError にする。
func NewProfile(in ProfileInput) (*Profile, error) {
	var v Violations
	p := &Profile{}
	required := func(field string, s *string, build func(string) error) {
		if s == nil {
			v.Missing(field)
			return
		}
		v.Add(field, build(*s))
	}
	required("employee_num", in.EmployeeNum, func(s string) (err error) { p.EmployeeNum, err = NewEmployeeNum(s); return })
	required("last_name", in.LastName, func(s string) (err error) { p.LastName, err = NewPersonName(s); return })
	required("first_name", in.FirstName, func(s string) (err error) { p.FirstName, err = NewPersonName(s); return })
	if in.PhsNumber != nil {
		phs, err := NewPhsNumber(*in.PhsNumber)
		v.Add("phs_number", err)
		p.PhsNumber = &phs
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

// SignUp は、自分でサインアップしたアカウントを作る。メールアドレスは未検証。
func SignUp(email Email, hash PasswordHash) *Account {
	return &Account{Email: email, PasswordHash: hash}
}

// CreateByAdmin は、管理者が作るアカウントを作る。メールアドレスは検証済みとし、
// パスワードは、案内のメールから設定するまで使えない値（unusable）にしておく。
func CreateByAdmin(email Email, unusable PasswordHash, profile *Profile) *Account {
	return &Account{Email: email, EmailVerified: true, PasswordHash: unusable, Profile: profile}
}

// AdminProfile は、起動時に作る管理者のユーザー情報（Python 版と同じ値）。
func AdminProfile() *Profile {
	admin := PersonName{value: "admin"}
	return &Profile{EmployeeNum: EmployeeNum{value: "admin"}, LastName: admin, FirstName: admin}
}

// Initialized は、ユーザー情報を登録済みか。
func (a *Account) Initialized() bool { return a.Profile != nil }

// CanSignIn は、サインインできる状態か（ロックされていないか）。
func (a *Account) CanSignIn() bool { return !a.Locked }

// VerifyEmail は、メールアドレスを検証済みにする。
func (a *Account) VerifyEmail() { a.EmailVerified = true }

// ChangePassword はパスワードを変える。パスワードを変えるとロックは解除される（再設定でのロック解除）。
func (a *Account) ChangePassword(hash PasswordHash) {
	a.PasswordHash = hash
	a.Locked = false
}

// Rehash は、同じパスワードを新しい方式のハッシュで持ち直す（ロックの状態は変えない）。
func (a *Account) Rehash(hash PasswordHash) { a.PasswordHash = hash }

// Lock はアカウントをロックする。
func (a *Account) Lock(now time.Time) {
	a.Locked = true
	a.LockedAt = &now
}

// MakeAdmin は管理者にする。
func (a *Account) MakeAdmin() { a.IsAdmin = true }

// RestoreProfile は、保存済みの（確かめ済みの）値からユーザー情報を作り直す（リポジトリ用）。
func RestoreProfile(employeeNum, lastName, firstName string, phsNumber *string) *Profile {
	p := &Profile{
		EmployeeNum: EmployeeNum{value: employeeNum},
		LastName:    PersonName{value: lastName},
		FirstName:   PersonName{value: firstName},
	}
	if phsNumber != nil {
		p.PhsNumber = &PhsNumber{value: *phsNumber}
	}
	return p
}
