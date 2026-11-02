package claims

import (
	"reflect"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func accountID(t *testing.T, v int64) value.AccountID {
	t.Helper()
	id, err := value.NewAccountID(v)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAccessClaimsWithoutProfile(t *testing.T) {
	got := AccessClaims(model.Subject{AccountID: accountID(t, 7), Email: "a@example.com"}, value.DefaultAudience())

	want := map[string]any{"id": int64(7), "email": "a@example.com", "validated": false, "aud": "authentication", "initialized": false}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestAccessClaimsWithProfile(t *testing.T) {
	s := model.Subject{AccountID: accountID(t, 7), Email: "a@example.com", Profile: &model.SubjectProfile{EmployeeNum: "A001", LastName: "山田", FirstName: "太郎"}}
	app1, _ := value.NewAudience("app1")

	noOrg := AccessClaims(s, app1)
	if noOrg["name"] != "山田 太郎" || noOrg["organization_id"] != nil || noOrg["organization_name"] != "" ||
		noOrg["is_admin"] != false || noOrg["phs_number"] != (*string)(nil) || noOrg["aud"] != "app1" {
		t.Errorf("所属なし: %v", noOrg)
	}

	s.Organization = &model.Organization{ID: 3, Name: "課", FullName: "部 課"}
	withOrg := AccessClaims(s, app1)
	if withOrg["organization_id"] != int64(3) || withOrg["organization_full_name"] != "部 課" {
		t.Errorf("所属あり: %v", withOrg)
	}
}

func TestRefreshClaimsRoundTrip(t *testing.T) {
	key, _ := value.NewSessionKey("key")
	sid, err := model.NewRefreshSessionID(accountID(t, 7), key, value.DefaultAudience())
	if err != nil {
		t.Fatal(err)
	}
	s, err := model.NewRefreshSession(sid, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	// JSON numbers decode as float64.
	c := RefreshClaims(s)
	c["id"] = float64(7)
	got, ok := ParseRefreshClaims(c, value.DefaultAudience())
	if !ok || got != sid {
		t.Errorf("got = %+v, ok = %v", got, ok)
	}
}

func TestParseRefreshClaimsRejectsBadValues(t *testing.T) {
	for _, c := range []map[string]any{
		{"id": float64(0), "key": "key"},
		{"id": float64(-1), "key": "key"},
		{"id": float64(7), "key": ""},
		{"id": float64(7)},
		{"key": "key"},
		{"id": "7", "key": "key"},
	} {
		if _, ok := ParseRefreshClaims(c, value.DefaultAudience()); ok {
			t.Errorf("%v を受け付けました", c)
		}
	}
}
