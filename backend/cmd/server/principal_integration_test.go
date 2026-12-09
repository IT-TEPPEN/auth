//go:build integration

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// A system user may name this application ("authentication") as its application, so its access
// token passes the aud check here. On the cookie routes it must not become a user (it used to be
// "account 0"): it is an invalid access token (ADR-019).
func TestSystemUserTokenIsNotASignedInUser(t *testing.T) {
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")

	var su struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users", map[string]any{"username": "svc", "application_urls": []string{"authentication"}}, nil), &su)
	var key struct {
		AccessKey string `json:"access_key"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users/"+su.ID+"/access-keys", map[string]any{"name": "k"}, nil), &key)
	var sys struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(newClient().ok("POST", "/api/v2/tokens", map[string]any{"grant_type": "access_key"},
		map[string]string{"Authorization": "Basic " + key.AccessKey}), &sys)

	cookies := map[string]string{"Cookie": "access_token=" + sys.AccessToken + "; refresh_token=" + sys.RefreshToken}
	expect(newClient(), "GET", "/api/auth/sign-in", nil, cookies, http.StatusUnauthorized, "UTK201")
	expect(newClient(), "GET", "/api/v2/system-users", nil, cookies, http.StatusUnauthorized, "UTK201")

	// The user's own cookies still work.
	expect(user, "GET", "/api/auth/sign-in", nil, nil, http.StatusOK, `"email":"user@example.com"`)
}

// Other applications check a token with sign-in-from-token, which answers with a user. A system
// user's access token for the same application is not a user's (ADR-020); it used to pass with
// an empty id.
func TestSignInFromTokenAcceptsOnlyUsers(t *testing.T) {
	_, newClient, expect := startApp(t)
	user, userID := signedUp(newClient, "user@example.com", "A001")

	var su struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users", map[string]any{"username": "svc", "application_urls": []string{"app1"}}, nil), &su)
	var key struct {
		AccessKey string `json:"access_key"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users/"+su.ID+"/access-keys", map[string]any{"name": "k"}, nil), &key)
	var sys struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(newClient().ok("POST", "/api/v2/tokens", map[string]any{"grant_type": "access_key"},
		map[string]string{"Authorization": "Basic " + key.AccessKey}), &sys)
	expect(newClient(), "GET", "/api/auth/sign-in-from-token?usecase=app1", nil,
		map[string]string{"Authorization": "Bearer " + sys.AccessToken}, http.StatusUnauthorized, "UTK201")

	var app struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/tokens", map[string]any{"usecase": "app1"}, nil), &app)
	expect(newClient(), "GET", "/api/auth/sign-in-from-token?usecase=app1", nil,
		map[string]string{"Authorization": "Bearer " + app.AccessToken}, http.StatusOK, fmt.Sprintf(`"id":%d`, userID))
}
