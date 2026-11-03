package value

import "errors"

var ErrInvalidOrganizationID = errors.New("組織の ID が正しくありません")

// OrganizationID refers to an organization in the organization context.
type OrganizationID struct{ value int64 }

func NewOrganizationID(v int64) (OrganizationID, error) {
	if v <= 0 {
		return OrganizationID{}, ErrInvalidOrganizationID
	}
	return OrganizationID{value: v}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreOrganizationID(v int64) OrganizationID { return OrganizationID{value: v} }

func (id OrganizationID) Int64() int64 { return id.value }
