package value

import "strings"

// EmployeeNum is 1-11 characters.
type EmployeeNum struct{ value string }

func NewEmployeeNum(s string) (EmployeeNum, error) {
	if err := checkLength(s, 1, 11); err != nil {
		return EmployeeNum{}, err
	}
	return EmployeeNum{value: s}, nil
}

func (e EmployeeNum) String() string { return e.value }

// PersonName is a family or given name of 1-50 characters. Surrounding spaces (full-width ones
// included) are removed first, so a name of spaces only is too short.
type PersonName struct{ value string }

func NewPersonName(s string) (PersonName, error) {
	s = strings.TrimSpace(s)
	if err := checkLength(s, 1, 50); err != nil {
		return PersonName{}, err
	}
	return PersonName{value: s}, nil
}

func (n PersonName) String() string { return n.value }

// PhsNumber is 4 characters.
type PhsNumber struct{ value string }

func NewPhsNumber(s string) (PhsNumber, error) {
	if err := checkLength(s, 4, 4); err != nil {
		return PhsNumber{}, err
	}
	return PhsNumber{value: s}, nil
}

func (p PhsNumber) String() string { return p.value }

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreEmployeeNum(s string) EmployeeNum { return EmployeeNum{value: s} }

func RestorePersonName(s string) PersonName { return PersonName{value: s} }

func RestorePhsNumber(s string) PhsNumber { return PhsNumber{value: s} }
