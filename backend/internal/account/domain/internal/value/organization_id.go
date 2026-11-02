package value

import "errors"

// ErrInvalidOrganizationID は、正しくない組織の ID（0 以下）。
var ErrInvalidOrganizationID = errors.New("組織の ID が正しくありません")

// OrganizationID は、所属組織の ID（organization コンテキストの ID の値）。1 以上。
type OrganizationID struct{ value int64 }

// NewOrganizationID は ID を確かめて作る。
func NewOrganizationID(v int64) (OrganizationID, error) {
	if v <= 0 {
		return OrganizationID{}, ErrInvalidOrganizationID
	}
	return OrganizationID{value: v}, nil
}

// RestoreOrganizationID は、保存済みの値から作り直す。値は確かめない。
// 呼んでよいのは、このコンテキストの domain と infra だけ（archtest で確かめる）。
func RestoreOrganizationID(v int64) OrganizationID { return OrganizationID{value: v} }

// Int64 は値を返す。
func (id OrganizationID) Int64() int64 { return id.value }
