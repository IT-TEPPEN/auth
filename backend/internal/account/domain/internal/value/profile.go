package value

// Profile has no identity of its own: it belongs to an Account and is replaced as a whole.
type Profile struct {
	employeeNum    EmployeeNum
	lastName       PersonName
	firstName      PersonName
	phsNumber      *PhsNumber
	organizationID *OrganizationID // nil if the user belongs to no organization
}

// NewProfile belongs to no organization until one is assigned.
func NewProfile(employeeNum EmployeeNum, lastName, firstName PersonName, phsNumber *PhsNumber) *Profile {
	return &Profile{employeeNum: employeeNum, lastName: lastName, firstName: firstName, phsNumber: phsNumber}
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
