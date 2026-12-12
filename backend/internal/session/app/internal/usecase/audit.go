package usecase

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
	actionListSigningKeys = "signing_keys:list"
)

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
		// Keys are added on schedule, not by a person.
		return audit.Event{
			Actor: audit.SystemActor, Action: actionCreateSigningKey,
			Target: &audit.Target{Type: "signing_keys", ID: e.Key.ID().String()}, Result: audit.Success,
			Details: map[string]any{
				"purpose":       e.Key.Purpose().String(),
				"signing_from":  e.Key.SigningFrom(),
				"signing_until": e.Key.SigningUntil(),
			},
		}, nil
	}
	return audit.Event{}, fmt.Errorf("no audit event for %T", event)
}
