package value

import "errors"

var ErrInvalidAccountStatus = errors.New("アカウントの状態が正しくありません")

// AccountStatus is whether an account may be used (ADR-013). Only the Status... values are valid.
// It is not stored as text: an account is deactivated or deleted when it has that time; deleted wins.
type AccountStatus struct{ value string }

// The values are also the API's status field.
var (
	StatusActive = AccountStatus{value: "active"}
	// StatusDeactivated: stopped by an admin, who can make it active again.
	StatusDeactivated = AccountStatus{value: "deactivated"}
	// StatusDeleted: removed by an admin for good. The record and the ID stay.
	StatusDeleted = AccountStatus{value: "deleted"}
)

func ParseAccountStatus(s string) (AccountStatus, error) {
	for _, st := range []AccountStatus{StatusActive, StatusDeactivated, StatusDeleted} {
		if st.value == s {
			return st, nil
		}
	}
	return AccountStatus{}, ErrInvalidAccountStatus
}

func (s AccountStatus) String() string { return s.value }

func (s AccountStatus) IsZero() bool { return s.value == "" }
