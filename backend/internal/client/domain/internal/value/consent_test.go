package value

import "testing"

func TestConsentIDNeedsAnAppAndAPerson(t *testing.T) {
	account, _ := NewAccountID(7)
	if _, err := NewConsentID(AppID{}, account); err != ErrInvalidAppID {
		t.Errorf("err = %v", err)
	}
	if _, err := NewConsentID(RestoreAppID("app_1"), AccountID{}); err != ErrInvalidAccountID {
		t.Errorf("err = %v", err)
	}
}
