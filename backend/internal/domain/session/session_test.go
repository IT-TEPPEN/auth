package session

import (
	"reflect"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/domain/account"
)

func TestAccessClaimsWithoutProfile(t *testing.T) {
	a := account.SignUp(account.EmailFromTrusted("a@example.com"), "x")
	a.ID = 7

	got := AccessClaims(&Subject{Account: a}, DefaultAudience)

	want := map[string]any{"id": int64(7), "email": "a@example.com", "validated": false, "aud": "authentication", "initialized": false}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestAccessClaimsWithProfile(t *testing.T) {
	num, last, first := "A001", "山田", "太郎"
	p, err := account.NewProfile(account.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first})
	if err != nil {
		t.Fatal(err)
	}
	a := account.CreateByAdmin(account.EmailFromTrusted("a@example.com"), "x", p)
	a.ID = 7

	noOrg := AccessClaims(&Subject{Account: a}, "app1")
	if noOrg["name"] != "山田 太郎" || noOrg["organization_id"] != nil || noOrg["organization_name"] != "" ||
		noOrg["is_admin"] != false || noOrg["phs_number"] != (*string)(nil) || noOrg["aud"] != "app1" {
		t.Errorf("所属なし: %v", noOrg)
	}

	withOrg := AccessClaims(&Subject{Account: a, Organization: &Organization{ID: 3, Name: "課", FullName: "部 課"}}, "app1")
	if withOrg["organization_id"] != int64(3) || withOrg["organization_full_name"] != "部 課" {
		t.Errorf("所属あり: %v", withOrg)
	}
}
