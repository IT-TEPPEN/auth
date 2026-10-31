package claims

import (
	"reflect"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
)

func TestAccessClaimsWithoutProfile(t *testing.T) {
	got := AccessClaims(model.Subject{AccountID: 7, Email: "a@example.com"}, model.DefaultAudience)

	want := map[string]any{"id": int64(7), "email": "a@example.com", "validated": false, "aud": "authentication", "initialized": false}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestAccessClaimsWithProfile(t *testing.T) {
	s := model.Subject{AccountID: 7, Email: "a@example.com", Profile: &model.SubjectProfile{EmployeeNum: "A001", LastName: "山田", FirstName: "太郎"}}

	noOrg := AccessClaims(s, "app1")
	if noOrg["name"] != "山田 太郎" || noOrg["organization_id"] != nil || noOrg["organization_name"] != "" ||
		noOrg["is_admin"] != false || noOrg["phs_number"] != (*string)(nil) || noOrg["aud"] != "app1" {
		t.Errorf("所属なし: %v", noOrg)
	}

	s.Organization = &model.Organization{ID: 3, Name: "課", FullName: "部 課"}
	withOrg := AccessClaims(s, "app1")
	if withOrg["organization_id"] != int64(3) || withOrg["organization_full_name"] != "部 課" {
		t.Errorf("所属あり: %v", withOrg)
	}
}

func TestRefreshClaimsRoundTrip(t *testing.T) {
	s, err := model.NewRefreshSession(7, "key", model.DefaultAudience, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	// JSON を通ると数値は float64 になる
	c := RefreshClaims(s)
	c["id"] = float64(7)
	id, key, ok := ParseRefreshClaims(c)
	if !ok || id != 7 || key != "key" {
		t.Errorf("id=%d key=%s ok=%v", id, key, ok)
	}
	if _, err := model.NewRefreshSession(0, "key", model.DefaultAudience, time.Now()); err == nil {
		t.Error("ID が 0 のセッションを作れました")
	}
}
