package model

import "github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"

// Profile はユーザー情報（社員番号・氏名など）。
type Profile struct {
	employeeNum    value.EmployeeNum
	lastName       value.PersonName
	firstName      value.PersonName
	phsNumber      *value.PhsNumber
	organizationID *value.OrganizationID // 所属組織。所属していなければ nil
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
	var v value.Violations
	p := &Profile{}
	required := func(field string, s *string, build func(string) error) {
		raw, err := value.Required(s)
		if err != nil {
			v.Add(field, err)
			return
		}
		v.Add(field, build(raw))
	}
	required("employee_num", in.EmployeeNum, func(s string) (err error) { p.employeeNum, err = value.NewEmployeeNum(s); return })
	required("last_name", in.LastName, func(s string) (err error) { p.lastName, err = value.NewPersonName(s); return })
	required("first_name", in.FirstName, func(s string) (err error) { p.firstName, err = value.NewPersonName(s); return })
	if in.PhsNumber != nil {
		phs, err := value.NewPhsNumber(*in.PhsNumber)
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
	admin := value.RestorePersonName("admin")
	return &Profile{employeeNum: value.RestoreEmployeeNum("admin"), lastName: admin, firstName: admin}
}

// EmployeeNum は社員番号を返す。
func (p *Profile) EmployeeNum() value.EmployeeNum { return p.employeeNum }

// LastName は姓を返す。
func (p *Profile) LastName() value.PersonName { return p.lastName }

// FirstName は名を返す。
func (p *Profile) FirstName() value.PersonName { return p.firstName }

// PhsNumber は PHS の番号を返す。なければ nil。
func (p *Profile) PhsNumber() *value.PhsNumber { return p.phsNumber }

// OrganizationID は所属組織の ID を返す。所属していなければ nil。
func (p *Profile) OrganizationID() *value.OrganizationID { return p.organizationID }
