package domain

import (
	"errors"
	"time"
)

// ErrInvalidID は、払い出されていない ID（0 以下）でエンティティを作ろうとしたこと。
var ErrInvalidID = errors.New("ID が払い出されていません")

// ErrProfileExists は、ユーザー情報をすでに持つアカウントに、ユーザー情報を加えようとしたこと。
var ErrProfileExists = errors.New("ユーザー情報はすでに登録されています")

// Account はアカウント（集約のルート）。
//
// 小さな型（資格情報・ロックの状態・ユーザー情報）を名前付きのフィールドで持ち、
// それぞれの決まりはその型が持つ。フィールドは非公開で、状態はメソッドでだけ変わる。
type Account struct {
	id         ID
	credential credential
	lock       lockState
	admin      bool
	profile    *Profile // サインアップしただけの間は nil
}

// credential は、サインインに使う資格情報。
type credential struct {
	email         Email
	passwordHash  PasswordHash
	emailVerified bool
}

// lockState は、連続失敗によるロックの状態。
type lockState struct {
	locked   bool
	lockedAt *time.Time
}

// SignUp は、自分でサインアップしたアカウントを作る。メールアドレスは未検証。
func SignUp(id ID, email Email, hash PasswordHash) (*Account, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}
	return &Account{id: id, credential: credential{email: email, passwordHash: hash}}, nil
}

// CreateByAdmin は、管理者が作るアカウントを作る。メールアドレスは検証済みとし、
// パスワードは、案内のメールから設定するまで使えない値（unusable）にしておく。
func CreateByAdmin(id ID, email Email, unusable PasswordHash, profile *Profile) (*Account, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}
	if profile == nil {
		return nil, errors.New("ユーザー情報が必要です")
	}
	return &Account{id: id, credential: credential{email: email, passwordHash: unusable, emailVerified: true}, profile: profile}, nil
}

// NewAdmin は、起動時に作る管理者を作る（メールアドレス検証済み、ユーザー情報は「admin」）。
func NewAdmin(id ID, email Email, hash PasswordHash) (*Account, error) {
	a, err := CreateByAdmin(id, email, hash, AdminProfile())
	if err != nil {
		return nil, err
	}
	a.admin = true
	return a, nil
}

// ID は ID を返す。
func (a *Account) ID() ID { return a.id }

// Email はメールアドレスを返す。
func (a *Account) Email() Email { return a.credential.email }

// EmailVerified は、メールアドレスを検証済みか。
func (a *Account) EmailVerified() bool { return a.credential.emailVerified }

// PasswordHash はパスワードのハッシュを返す。
func (a *Account) PasswordHash() PasswordHash { return a.credential.passwordHash }

// IsAdmin は管理者か。
func (a *Account) IsAdmin() bool { return a.admin }

// Profile はユーザー情報を返す。未登録なら nil。
func (a *Account) Profile() *Profile { return a.profile }

// Initialized は、ユーザー情報を登録済みか。
func (a *Account) Initialized() bool { return a.profile != nil }

// CanSignIn は、サインインできる状態か（ロックされていないか）。
func (a *Account) CanSignIn() bool { return !a.lock.locked }

// VerifyEmail は、メールアドレスを検証済みにする。
func (a *Account) VerifyEmail() { a.credential.emailVerified = true }

// ChangePassword はパスワードを変える。パスワードを変えるとロックは解除される（再設定でのロック解除）。
func (a *Account) ChangePassword(hash PasswordHash) {
	a.credential.passwordHash = hash
	a.lock.locked = false
}

// Rehash は、同じパスワードを新しい方式のハッシュで持ち直す（ロックの状態は変えない）。
func (a *Account) Rehash(hash PasswordHash) { a.credential.passwordHash = hash }

// Lock はアカウントをロックする。
func (a *Account) Lock(now time.Time) {
	a.lock = lockState{locked: true, lockedAt: &now}
}

// AddAdminProfile は、ユーザー情報のないアカウントに管理者のユーザー情報を加え、管理者にする（起動時の処理）。
func (a *Account) AddAdminProfile() error {
	if a.profile != nil {
		return ErrProfileExists
	}
	a.profile = AdminProfile()
	a.admin = true
	return nil
}

// AccountSnapshot は、アカウントを保存・復元するための値（リポジトリ用）。
type AccountSnapshot struct {
	ID            int64
	Email         string
	EmailVerified bool
	PasswordHash  string
	IsAdmin       bool
	Locked        bool
	LockedAt      *time.Time
	Profile       *ProfileSnapshot
}

// Snapshot は、保存するための値を返す。
func (a *Account) Snapshot() AccountSnapshot {
	s := AccountSnapshot{
		ID: int64(a.id), Email: a.credential.email.String(), EmailVerified: a.credential.emailVerified,
		PasswordHash: string(a.credential.passwordHash), IsAdmin: a.admin,
		Locked: a.lock.locked, LockedAt: a.lock.lockedAt,
	}
	if a.profile != nil {
		p := a.profile.snapshot()
		s.Profile = &p
	}
	return s
}

// RestoreAccount は、保存済みの値からアカウントを作り直す。値は確かめない。
// 呼んでよいのは、このコンテキストの infra だけ（archtest で確かめる）。
func RestoreAccount(s AccountSnapshot) *Account {
	a := &Account{
		id: ID(s.ID),
		credential: credential{
			email: Email{value: s.Email}, passwordHash: PasswordHash(s.PasswordHash), emailVerified: s.EmailVerified,
		},
		lock:  lockState{locked: s.Locked, lockedAt: s.LockedAt},
		admin: s.IsAdmin,
	}
	if s.Profile != nil {
		a.profile = RestoreProfile(*s.Profile)
	}
	return a
}

// Profile はユーザー情報（社員番号・氏名など）。
type Profile struct {
	employeeNum    EmployeeNum
	lastName       PersonName
	firstName      PersonName
	phsNumber      *PhsNumber
	organizationID *int64 // 所属組織（organization コンテキストの ID）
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
	required("employee_num", in.EmployeeNum, func(s string) (err error) { p.employeeNum, err = NewEmployeeNum(s); return })
	required("last_name", in.LastName, func(s string) (err error) { p.lastName, err = NewPersonName(s); return })
	required("first_name", in.FirstName, func(s string) (err error) { p.firstName, err = NewPersonName(s); return })
	if in.PhsNumber != nil {
		phs, err := NewPhsNumber(*in.PhsNumber)
		v.Add("phs_number", err)
		p.phsNumber = &phs
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

// AdminProfile は、起動時に作る管理者のユーザー情報（Python 版と同じ値）。
func AdminProfile() *Profile {
	admin := PersonName{value: "admin"}
	return &Profile{employeeNum: EmployeeNum{value: "admin"}, lastName: admin, firstName: admin}
}

// EmployeeNum は社員番号を返す。
func (p *Profile) EmployeeNum() EmployeeNum { return p.employeeNum }

// LastName は姓を返す。
func (p *Profile) LastName() PersonName { return p.lastName }

// FirstName は名を返す。
func (p *Profile) FirstName() PersonName { return p.firstName }

// PhsNumber は PHS の番号を返す。なければ nil。
func (p *Profile) PhsNumber() *PhsNumber { return p.phsNumber }

// OrganizationID は所属組織の ID を返す。所属していなければ nil。
func (p *Profile) OrganizationID() *int64 { return p.organizationID }

// ProfileSnapshot は、ユーザー情報を保存・復元するための値（リポジトリ用）。
type ProfileSnapshot struct {
	EmployeeNum    string
	LastName       string
	FirstName      string
	PhsNumber      *string
	OrganizationID *int64
}

func (p *Profile) snapshot() ProfileSnapshot {
	s := ProfileSnapshot{
		EmployeeNum: p.employeeNum.String(), LastName: p.lastName.String(), FirstName: p.firstName.String(),
		OrganizationID: p.organizationID,
	}
	if p.phsNumber != nil {
		v := p.phsNumber.String()
		s.PhsNumber = &v
	}
	return s
}

// RestoreProfile は、保存済みの値からユーザー情報を作り直す。値は確かめない。
// 呼んでよいのは、このコンテキストの infra だけ（archtest で確かめる）。
func RestoreProfile(s ProfileSnapshot) *Profile {
	p := &Profile{
		employeeNum:    EmployeeNum{value: s.EmployeeNum},
		lastName:       PersonName{value: s.LastName},
		firstName:      PersonName{value: s.FirstName},
		organizationID: s.OrganizationID,
	}
	if s.PhsNumber != nil {
		p.phsNumber = &PhsNumber{value: *s.PhsNumber}
	}
	return p
}
