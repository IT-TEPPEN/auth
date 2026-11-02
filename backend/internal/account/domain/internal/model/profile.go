package model

import "github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"

type Profile struct {
	employeeNum    value.EmployeeNum
	lastName       value.PersonName
	firstName      value.PersonName
	phsNumber      *value.PhsNumber
	organizationID *value.OrganizationID // nil if the user belongs to no organization
}

type ProfileInput struct {
	EmployeeNum *string
	LastName    *string
	FirstName   *string
	PhsNumber   *string // optional
}

// NewProfile reports all invalid fields in one ValidationError.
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

// AdminProfile matches the Python version.
func AdminProfile() *Profile {
	admin := value.RestorePersonName("admin")
	return &Profile{employeeNum: value.RestoreEmployeeNum("admin"), lastName: admin, firstName: admin}
}

func (p *Profile) EmployeeNum() value.EmployeeNum { return p.employeeNum }

func (p *Profile) LastName() value.PersonName { return p.lastName }

func (p *Profile) FirstName() value.PersonName { return p.firstName }

func (p *Profile) PhsNumber() *value.PhsNumber { return p.phsNumber }

func (p *Profile) OrganizationID() *value.OrganizationID { return p.organizationID }
