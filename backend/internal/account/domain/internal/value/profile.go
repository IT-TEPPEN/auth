package value

// Profile has no identity of its own: it belongs to an Account and is replaced as a whole.
type Profile struct {
	employeeNum    EmployeeNum
	lastName       PersonName
	firstName      PersonName
	phsNumber      *PhsNumber
	organizationID *OrganizationID // nil if the user belongs to no organization
}

type ProfileInput struct {
	EmployeeNum *string
	LastName    *string
	FirstName   *string
	PhsNumber   *string // optional
}

// NewProfile reports all invalid fields in one ValidationError.
func NewProfile(in ProfileInput) (*Profile, error) {
	var v Violations
	p := &Profile{}
	required := func(field string, s *string, build func(string) error) {
		raw, err := Required(s)
		if err != nil {
			v.Add(field, err)
			return
		}
		v.Add(field, build(raw))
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

// RestoreProfile skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreProfile(employeeNum, lastName, firstName string, phsNumber *string, organizationID *int64) *Profile {
	p := &Profile{
		employeeNum: RestoreEmployeeNum(employeeNum),
		lastName:    RestorePersonName(lastName),
		firstName:   RestorePersonName(firstName),
	}
	if phsNumber != nil {
		phs := RestorePhsNumber(*phsNumber)
		p.phsNumber = &phs
	}
	if organizationID != nil {
		org := RestoreOrganizationID(*organizationID)
		p.organizationID = &org
	}
	return p
}

// AdminProfile is the startup admin's profile.
func AdminProfile() *Profile {
	admin := RestorePersonName("admin")
	return &Profile{employeeNum: RestoreEmployeeNum("admin"), lastName: admin, firstName: admin}
}

func (p *Profile) EmployeeNum() EmployeeNum { return p.employeeNum }

func (p *Profile) LastName() PersonName { return p.lastName }

func (p *Profile) FirstName() PersonName { return p.firstName }

func (p *Profile) PhsNumber() *PhsNumber { return p.phsNumber }

func (p *Profile) OrganizationID() *OrganizationID { return p.organizationID }

// WithOrganization returns a copy that belongs to the organization (nil: none).
func (p *Profile) WithOrganization(id *OrganizationID) *Profile {
	c := *p
	c.organizationID = id
	return &c
}
