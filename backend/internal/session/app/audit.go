package app

import (
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// Audit log actions of the session context (ADR-012).
const (
	actionSignOut       = "auth:sign_out"
	actionDeleteSession = "sessions:delete"
	// actionListAll is recorded only when refused: listing everyone's sessions is for admins.
	actionListAll = "sessions:list_all"

	actionCreateSigningKey = "signing_keys:create"
	// actionListSigningKeys is recorded only when refused, like actionListAll.
	actionListSigningKeys   = "signing_keys:list"
	actionRevokeSigningKey  = "signing_keys:revoke"
	actionRotateSigningKeys = "signing_keys:rotate"

	actionIssueSystemUserToken = "system_user_tokens:issue"
	// actionIssueUserTokens: an app got tokens of a person at the token endpoint (ADR-010 §2).
	actionIssueUserTokens = "user_tokens:issue"

	// actionStopUserTokens: the person stopped an app's refresh tokens.
	actionStopUserTokens = "user_tokens:stop"

	// The operations open to an access token (operation.go) are recorded only when refused.
	actionReadUsers         = "users:read"
	actionReadOrganizations = "organizations:read"
	actionReadSites         = "sites:read"
	actionTakeOutSecrets    = "secrets:take_out"
)

// The grant_type of a person's tokens, in the details of actionIssueUserTokens.
const (
	grantAuthorizationCode = "authorization_code"
	grantRefreshToken      = "refresh_token"
	grantTokenExchange     = "urn:ietf:params:oauth:grant-type:token-exchange"
)

func userTokensIssued(token domain.StandardAccessToken, grantType string) audit.Event {
	account, _ := token.Subject().AccountID()
	return audit.Event{
		Actor: audit.UserActor(account.Int64()), Action: actionIssueUserTokens,
		Target: &audit.Target{Type: "users", ID: token.Subject().String()}, Result: audit.Success,
		Details: map[string]any{
			"grant_type": grantType, "jti": token.JWTID().String(), "client_id": token.Client().String(),
			"aud": token.Audience().String(), "scope": token.Scopes().String(),
		},
	}
}

func signingKeyTarget(kid string) *audit.Target {
	return &audit.Target{Type: "signing_keys", ID: kid}
}

// sessionTarget names a session by its key, which the session lists show; the key cannot refresh
// a token without the signed refresh token.
func sessionTarget(k domain.SessionKey) *audit.Target {
	return &audit.Target{Type: "sessions", ID: k.String()}
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.SignedOut:
		return audit.Event{
			Actor: audit.UserActor(e.Session.AccountID().Int64()), Action: actionSignOut,
			Target: sessionTarget(e.Session.Key()), Result: audit.Success,
		}, nil
	case domain.RefreshSessionRemoved:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionDeleteSession,
			Target: sessionTarget(e.Session.Key()), Result: audit.Success,
		}, nil
	case domain.SigningKeyCreated:
		// Keys are added where the ring lacks one, not by a person.
		return audit.Event{
			Actor: audit.SystemActor, Action: actionCreateSigningKey,
			Target: signingKeyTarget(e.Key.ID().String()), Result: audit.Success,
			Details: map[string]any{
				"purpose":       e.Key.Purpose().String(),
				"signing_from":  e.Key.SigningFrom(),
				"signing_until": e.Key.SigningUntil(),
			},
		}, nil
	case domain.SigningKeyRevoked:
		details := map[string]any{"purpose": e.Key.Purpose().String(), "state": e.Before.String()}
		if e.Promoted != nil {
			details["promoted"] = e.Promoted.ID().String()
		}
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionRevokeSigningKey,
			Target: signingKeyTarget(e.Key.ID().String()), Result: audit.Success, Details: details,
		}, nil
	case domain.SigningKeysRotated:
		details := map[string]any{"purpose": e.Signing.Purpose().String()}
		if e.Previous != nil {
			details["previous"] = e.Previous.ID().String()
		}
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionRotateSigningKeys,
			Target: signingKeyTarget(e.Signing.ID().String()), Result: audit.Success, Details: details,
		}, nil
	}
	return audit.Event{}, fmt.Errorf("no audit event for %T", event)
}
