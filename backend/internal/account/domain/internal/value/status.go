package value

import "errors"

var ErrInvalidAccountStatus = errors.New("アカウントの状態が正しくありません")

// AccountStatus is whether an account may be used (ADR-013). Only the Status... values are valid.
// It is not stored as text: an account is deactivated when it has a deactivation time.
type AccountStatus struct{ value string }

// The values are also the API's status field.
var (
	StatusActive = AccountStatus{value: "active"}
	// StatusDeactivated: stopped by an admin, who can make it active again.
	StatusDeactivated = AccountStatus{value: "deactivated"}
)

func ParseAccountStatus(s string) (AccountStatus, error) {
	for _, st := range []AccountStatus{StatusActive, StatusDeactivated} {
		if st.value == s {
			return st, nil
		}
	}
	return AccountStatus{}, ErrInvalidAccountStatus
}

func (s AccountStatus) String() string { return s.value }

func (s AccountStatus) IsZero() bool { return s.value == "" }
