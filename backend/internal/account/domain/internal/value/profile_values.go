package value

// EmployeeNum は社員番号（1〜11 文字）。
type EmployeeNum struct{ value string }

// NewEmployeeNum は社員番号を確かめる。
func NewEmployeeNum(s string) (EmployeeNum, error) {
	if err := checkLength(s, 1, 11); err != nil {
		return EmployeeNum{}, err
	}
	return EmployeeNum{value: s}, nil
}

func (e EmployeeNum) String() string { return e.value }

// PersonName は姓または名（1〜50 文字）。
type PersonName struct{ value string }

// NewPersonName は姓・名を確かめる。
func NewPersonName(s string) (PersonName, error) {
	if err := checkLength(s, 1, 50); err != nil {
		return PersonName{}, err
	}
	return PersonName{value: s}, nil
}

func (n PersonName) String() string { return n.value }

// PhsNumber は PHS の番号（4 文字）。
type PhsNumber struct{ value string }

// NewPhsNumber は PHS の番号を確かめる。
func NewPhsNumber(s string) (PhsNumber, error) {
	if err := checkLength(s, 4, 4); err != nil {
		return PhsNumber{}, err
	}
	return PhsNumber{value: s}, nil
}

func (p PhsNumber) String() string { return p.value }

// RestoreEmployeeNum・RestorePersonName・RestorePhsNumber は、保存済みの値から作り直す。値は確かめない。
// 呼んでよいのは、このコンテキストの domain と infra だけ（archtest で確かめる）。
func RestoreEmployeeNum(s string) EmployeeNum { return EmployeeNum{value: s} }

// RestorePersonName は RestoreEmployeeNum を参照。
func RestorePersonName(s string) PersonName { return PersonName{value: s} }

// RestorePhsNumber は RestoreEmployeeNum を参照。
func RestorePhsNumber(s string) PhsNumber { return PhsNumber{value: s} }
