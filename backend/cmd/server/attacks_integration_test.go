//go:build integration

package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

// Attacks on the cookie sign-in and the token endpoints that the v3 API trusts. Each case is a
// request an attacker can make from outside.

func (c *client) cookie(name string) string {
	c.t.Helper()
	u, _ := url.Parse(c.base)
	for _, ck := range c.http.Jar.Cookies(u) {
		if ck.Name == name {
			return ck.Value
		}
	}
	c.t.Fatalf("no %s cookie", name)
	return ""
}

func cookies(access, refresh string) map[string]string {
	return map[string]string{"Cookie": "access_token=" + access + "; refresh_token=" + refresh}
}

func jwtParts(t *testing.T, token string) (header, payload map[string]any, signature string) {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("not a JWS: %s", token)
	}
	decode := func(s string, v any) {
		b, err := base64.RawURLEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, v); err != nil {
			t.Fatal(err)
		}
	}
	decode(parts[0], &header)
	decode(parts[1], &payload)
	return header, payload, parts[2]
}

func jwtSegment(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}

// forgedAdminTokens are the user's own access token turned into an administrator's in the ways an
// attacker would try: the payload changed under the real signature, alg "none", HS256 keyed with
// the published RSA modulus (algorithm confusion), and the attacker's own RSA key under the real kid.
func forgedAdminTokens(t *testing.T, access string, jwks []byte) map[string]string {
	t.Helper()
	header, payload, signature := jwtParts(t, access)
	payload["is_admin"] = true
	kid, _ := header["kid"].(string)

	var keys struct {
		Keys []struct {
			Kid string `json:"kid"`
			N   string `json:"n"`
		} `json:"keys"`
	}
	_ = json.Unmarshal(jwks, &keys)
	modulus := ""
	for _, k := range keys.Keys {
		if k.Kid == kid {
			modulus = k.N
		}
	}
	if modulus == "" {
		t.Fatalf("kid %s is not in the JWKS %s", kid, jwks)
	}

	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(payload))
	hs.Header["kid"] = kid
	hsToken, err := hs.SignedString([]byte(modulus))
	if err != nil {
		t.Fatal(err)
	}
	own, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rs := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims(payload))
	rs.Header["kid"] = kid
	rsToken, err := rs.SignedString(own)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"payload changed": jwtSegment(header) + "." + jwtSegment(payload) + "." + signature,
		"alg none":        jwtSegment(map[string]any{"alg": "none", "typ": "JWT", "kid": kid}) + "." + jwtSegment(payload) + ".",
		"HS256 by n":      hsToken,
		"own RSA key":     rsToken,
		"no kid":          jwtSegment(map[string]any{"alg": "RS256", "typ": "JWT"}) + "." + jwtSegment(payload) + "." + signature,
	}
}

// A signed-in user cannot make an administrator's access token: every forgery is an invalid access
// token, not a fallback to the refresh token.
func TestAttackForgedAccessTokenIsNotAnAdministrator(t *testing.T) {
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	expect(user, "GET", "/api/v3/signing-keys", nil, nil, http.StatusForbidden, "USK001")

	_, jwks := newClient().do("GET", "/api/tokens/jwks", nil, nil)
	refresh := user.cookie("refresh_token")
	for name, forged := range forgedAdminTokens(t, user.cookie("access_token"), jwks) {
		t.Run(name, func(t *testing.T) {
			for _, path := range []string{"/api/v3/signing-keys", "/api/v3/audit-events", "/api/v3/apps"} {
				expect(newClient(), "GET", path, nil, cookies(forged, refresh), http.StatusUnauthorized, "UTK201")
			}
		})
	}
}

// Tokens issued for another application (aud) and refresh tokens are not this application's
// access tokens, and a refresh token for one audience does not refresh another.
func TestAttackTokensOfAnotherAudienceOrKind(t *testing.T) {
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	var app struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/tokens", map[string]any{"usecase": "app1"}, nil), &app)
	refresh := user.cookie("refresh_token")

	// An application that received the user's tokens replays them on this application.
	expect(newClient(), "GET", "/api/v3/apps", nil, cookies(app.AccessToken, app.RefreshToken), http.StatusUnauthorized, "UTK201")
	expect(newClient(), "GET", "/api/v3/apps", nil, cookies(app.AccessToken, refresh), http.StatusUnauthorized, "UTK201")
	expect(newClient(), "POST", "/api/auth/refresh", nil, map[string]string{"Cookie": "refresh_token=" + app.RefreshToken}, http.StatusUnauthorized, "UTK104")
	bearer := map[string]string{"Authorization": "Bearer " + app.RefreshToken}
	expect(newClient(), "POST", "/api/tokens/refresh", map[string]any{"usecase": "app2"}, bearer, http.StatusUnauthorized, "UTK104")
	expect(newClient(), "POST", "/api/tokens/refresh", map[string]any{"usecase": "authentication"}, bearer, http.StatusUnauthorized, "UTK104")
	// This application's refresh token does not become another application's tokens without sign-in.
	expect(newClient(), "POST", "/api/tokens/refresh", map[string]any{"usecase": "app1"},
		map[string]string{"Authorization": "Bearer " + refresh}, http.StatusUnauthorized, "UTK104")

	// No one gets tokens for this application from the other applications' endpoint.
	expect(user, "POST", "/api/tokens", map[string]any{"usecase": "authentication"}, nil, http.StatusBadRequest, "UTK002")

	// A refresh token is not an access token, here or for the other applications.
	expect(newClient(), "GET", "/api/v3/apps", nil, cookies(refresh, refresh), http.StatusUnauthorized, "UTK201")
	expect(newClient(), "GET", "/api/auth/sign-in-from-token?usecase=app1", nil, bearer, http.StatusUnauthorized, "UTK201")
	expect(newClient(), "GET", "/api/auth/sign-in-from-token?usecase=app2", nil,
		map[string]string{"Authorization": "Bearer " + app.AccessToken}, http.StatusUnauthorized, "UTK201")

	// After sign-out, the refresh token no longer refreshes; the access token is left to expire (ADR-013).
	expect(user, "DELETE", "/api/auth/sign-in", nil, nil, http.StatusNoContent, "")
	expect(newClient(), "POST", "/api/auth/refresh", nil, map[string]string{"Cookie": "refresh_token=" + refresh}, http.StatusUnauthorized, "UTK104")
}

// Apps and their APIs: someone who does not own an app neither reads nor changes it, and no one
// changes the auth app's own API.
func TestAttackAppsOfSomeoneElse(t *testing.T) {
	_, newClient, expect := startApp(t)
	admin := signedInAdmin(newClient)
	owner, ownerID := signedUp(newClient, "owner@example.com", "A001")
	attacker, attackerID := signedUp(newClient, "attacker@example.com", "A002")

	var app struct {
		ID     string  `json:"id"`
		Owners []int64 `json:"owners"`
	}
	// Fields the API does not take (owners) are not taken from the body.
	_ = json.Unmarshal(owner.ok("POST", "/api/v3/apps", map[string]any{"name": "注文", "owners": []int64{attackerID}}, nil), &app)
	if len(app.Owners) != 1 || app.Owners[0] != ownerID {
		t.Fatalf("owners = %v, want only %d", app.Owners, ownerID)
	}
	appPath := "/api/v3/apps/" + app.ID

	expect(attacker, "GET", appPath, nil, nil, http.StatusForbidden, "UCA002")
	expect(attacker, "PATCH", appPath, map[string]any{"version": 99, "name": "乗っ取り"}, nil, http.StatusForbidden, "UCA003")
	expect(attacker, "POST", appPath+"/owners", map[string]any{"account_id": attackerID}, nil, http.StatusForbidden, "UCA003")
	expect(attacker, "DELETE", fmt.Sprintf("%s/owners/%d", appPath, ownerID), nil, nil, http.StatusForbidden, "UCA003")
	if _, list := attacker.do("GET", "/api/v3/apps", nil, nil); strings.Contains(string(list), app.ID) {
		t.Errorf("another person's app is listed: %s", list)
	}

	expect(attacker, "POST", "/api/v3/apis", map[string]any{"app_id": app.ID, "name": "注文 API"}, nil, http.StatusForbidden, "UAP002")
	var api struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(owner.ok("POST", "/api/v3/apis", map[string]any{"app_id": app.ID, "name": "注文 API",
		"scopes": []map[string]any{{"name": "orders:read"}}}, nil), &api)
	expect(attacker, "PATCH", "/api/v3/apis/"+api.ID, map[string]any{"version": 1, "scopes": []map[string]any{{"name": "orders:admin"}}},
		nil, http.StatusForbidden, "UAP004")

	var apis struct {
		Items []struct {
			ID      string `json:"id"`
			BuiltIn bool   `json:"built_in"`
			Version int64  `json:"version"`
		} `json:"items"`
	}
	_ = json.Unmarshal(attacker.ok("GET", "/api/v3/apis", nil, nil), &apis)
	for _, a := range apis.Items {
		if !a.BuiltIn {
			continue
		}
		change := map[string]any{"version": a.Version, "scopes": []map[string]any{{"name": "admin"}}}
		expect(attacker, "PATCH", "/api/v3/apis/"+a.ID, change, nil, http.StatusConflict, "UAP007")
		expect(admin, "PATCH", "/api/v3/apis/"+a.ID, change, nil, http.StatusConflict, "UAP007")
	}

	// The owner cannot leave the app to a deactivated owner only.
	owner.ok("POST", appPath+"/owners", map[string]any{"account_id": attackerID}, nil)
	admin.ok("PATCH", fmt.Sprintf("/api/users/%d/active/0", attackerID), nil, nil)
	expect(owner, "DELETE", fmt.Sprintf("%s/owners/%d", appPath, ownerID), nil, nil, http.StatusConflict, "UCA008")
}

// Groups: a person outside a group neither reads nor changes it, and a member is not a manager.
func TestAttackGroupsOfSomeoneElse(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	manager, managerID := signedUp(newClient, "manager@example.com", "A001")
	member, memberID := signedUp(newClient, "member@example.com", "A002")
	outsider, outsiderID := signedUp(newClient, "outsider@example.com", "A003")

	var group struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム", "managers": []int64{outsiderID}}, nil), &group)
	groupPath := "/api/v3/groups/" + group.ID
	manager.ok("POST", groupPath+"/members", map[string]any{"account_id": memberID}, nil)
	expect(manager, "GET", groupPath, nil, nil, http.StatusOK, fmt.Sprintf(`"managers":[%d]`, managerID))

	expect(outsider, "GET", groupPath, nil, nil, http.StatusForbidden, "UGR002")
	expect(outsider, "POST", groupPath+"/members", map[string]any{"account_id": outsiderID}, nil, http.StatusForbidden, "UGR003")
	expect(outsider, "DELETE", groupPath, nil, nil, http.StatusForbidden, "UGR004")
	if _, list := outsider.do("GET", "/api/v3/groups", nil, nil); strings.Contains(string(list), group.ID) {
		t.Errorf("a group the person is not in is listed: %s", list)
	}

	expect(member, "POST", groupPath+"/managers", map[string]any{"account_id": memberID}, nil, http.StatusForbidden, "UGR003")
	expect(member, "PATCH", groupPath, map[string]any{"version": 1, "name": "乗っ取り"}, nil, http.StatusForbidden, "UGR003")
	expect(member, "DELETE", fmt.Sprintf("%s/members/%d", groupPath, managerID), nil, nil, http.StatusForbidden, "UGR003")
	expect(member, "DELETE", fmt.Sprintf("%s/managers/%d", groupPath, managerID), nil, nil, http.StatusForbidden, "UGR003")
	expect(member, "DELETE", groupPath, nil, nil, http.StatusForbidden, "UGR004")
}

// Taking a system user out of a group is open to the system user's managers (ADR-022 §3), but it
// must not show them a group they may not read: who is in it is for its members (canRead).
func TestAttackSystemUserManagerDoesNotReadTheGroup(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	manager, _ := signedUp(newClient, "manager@example.com", "A001")
	_, memberID := signedUp(newClient, "member@example.com", "A002")
	outsider, outsiderID := signedUp(newClient, "outsider@example.com", "A003")

	var group struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	groupPath := "/api/v3/groups/" + group.ID
	manager.ok("POST", groupPath+"/members", map[string]any{"account_id": memberID}, nil)
	systemUser := systemUserOf(t, manager, approvedApp(t, newClient, manager, "決済"), "payments")
	manager.ok("POST", groupPath+"/system-users", map[string]any{"system_user_id": systemUser}, nil)
	manager.ok("POST", "/api/v3/system-users/"+systemUser+"/managers", map[string]any{"account_id": outsiderID}, nil)

	expect(outsider, "GET", groupPath, nil, nil, http.StatusForbidden, "UGR002")
	if status, body := outsider.do("DELETE", groupPath+"/system-users/"+systemUser, nil, nil); status != http.StatusNoContent || len(body) != 0 {
		t.Errorf("remove = %d %s, want 204 without the group", status, body)
	}
	expect(manager, "GET", groupPath, nil, nil, http.StatusOK, `"system_users":[]`)

	// Those who may read the group still get it back.
	manager.ok("POST", groupPath+"/system-users", map[string]any{"system_user_id": systemUser}, nil)
	expect(manager, "DELETE", groupPath+"/system-users/"+systemUser, nil, nil, http.StatusOK, `"system_users":[]`)
}

// Secret items: a person outside the group reaches nothing, a member does not do a manager's part,
// no answer carries a secret, and leaving the group ends access at once (not at token expiry).
func TestAttackSecretItemsOfAnotherGroup(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	manager, _ := signedUp(newClient, "manager@example.com", "A001")
	member, memberID := signedUp(newClient, "member@example.com", "A002")
	outsider, _ := signedUp(newClient, "outsider@example.com", "A003")

	var group, otherGroup struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	_ = json.Unmarshal(outsider.ok("POST", "/api/v3/groups", map[string]any{"name": "自分のチーム"}, nil), &otherGroup)
	groupPath := "/api/v3/groups/" + group.ID
	manager.ok("POST", groupPath+"/members", map[string]any{"account_id": memberID}, nil)

	const secretValue = "s3cr3t-value-never-shown-0001"
	var item struct {
		ID string `json:"id"`
	}
	status, created := member.do("POST", "/api/v3/secrets", map[string]any{
		"group_id": group.ID, "kind": "generic", "name": "DB", "usage": "system", "secrets": map[string]string{"password": secretValue},
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("register = %d %s", status, created)
	}
	_ = json.Unmarshal(created, &item)
	itemPath := "/api/v3/secrets/" + item.ID

	expect(outsider, "GET", itemPath, nil, nil, http.StatusForbidden, "USE002")
	expect(outsider, "POST", itemPath+"/versions", map[string]any{"secrets": map[string]string{"password": "mine"}}, nil, http.StatusForbidden, "USE008")
	expect(outsider, "POST", itemPath+"/rotate", nil, nil, http.StatusForbidden, "USE008")
	expect(outsider, "PATCH", itemPath, map[string]any{"usage": "shown"}, nil, http.StatusForbidden, "USE009")
	expect(outsider, "POST", itemPath+"/suspend", nil, nil, http.StatusForbidden, "USE009")
	expect(outsider, "PUT", itemPath+"/rotation-interval", map[string]any{"days": 30}, nil, http.StatusForbidden, "USE009")
	expect(outsider, "DELETE", itemPath, nil, nil, http.StatusForbidden, "USE009")
	expect(outsider, "GET", "/api/v3/secrets?group_id="+group.ID, nil, nil, http.StatusOK, `{"items":[]}`)
	// An item registered into a group of one's own does not move another group's item.
	expect(outsider, "GET", "/api/v3/secrets/"+otherGroup.ID, nil, nil, http.StatusNotFound, "USE001")

	expect(member, "PATCH", itemPath, map[string]any{"usage": "shown"}, nil, http.StatusForbidden, "USE009")
	expect(member, "POST", itemPath+"/suspend", nil, nil, http.StatusForbidden, "USE009")
	expect(member, "PUT", itemPath+"/rotation-interval", map[string]any{"days": 30}, nil, http.StatusForbidden, "USE009")
	expect(member, "DELETE", itemPath, nil, nil, http.StatusForbidden, "USE009")

	for _, c := range []*client{member, manager} {
		for _, path := range []string{itemPath, "/api/v3/secrets", "/api/v3/secrets?group_id=" + group.ID} {
			if _, body := c.do("GET", path, nil, nil); strings.Contains(string(body), secretValue) {
				t.Errorf("GET %s shows the secret: %s", path, body)
			}
		}
	}

	expect(member, "GET", itemPath, nil, nil, http.StatusOK, item.ID)
	manager.ok("DELETE", fmt.Sprintf("%s/members/%d", groupPath, memberID), nil, nil)
	expect(member, "GET", itemPath, nil, nil, http.StatusForbidden, "USE002")
	expect(member, "POST", itemPath+"/versions", map[string]any{"secrets": map[string]string{"password": "mine"}}, nil, http.StatusForbidden, "USE008")
	expect(member, "POST", itemPath+"/rotate", nil, nil, http.StatusForbidden, "USE008")
	expect(member, "GET", "/api/v3/secrets", nil, nil, http.StatusOK, `{"items":[]}`)
}

// Administrators' v3 endpoints refuse everyone else.
func TestAttackAdministratorEndpointsAsAUser(t *testing.T) {
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	expect(user, "GET", "/api/v3/audit-events", nil, nil, http.StatusForbidden, "")
	expect(user, "GET", "/api/v3/audit-events/export", nil, nil, http.StatusForbidden, "")
	expect(user, "GET", "/api/v3/signing-keys", nil, nil, http.StatusForbidden, "USK001")
	expect(user, "POST", "/api/v3/signing-keys/rotate", nil, nil, http.StatusForbidden, "USK003")
	expect(user, "POST", "/api/v3/signing-keys/some-kid/revoke", nil, nil, http.StatusForbidden, "USK002")
	expect(newClient(), "GET", "/api/v3/audit-events", nil, nil, http.StatusUnauthorized, "")
}
