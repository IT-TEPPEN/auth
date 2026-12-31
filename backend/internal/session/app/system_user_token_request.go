package app

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// systemUserTokenRequest is what an app asks for as one of its system users. A part that is malformed
// is zero.
type systemUserTokenRequest struct {
	app      domain.ClientID
	subject  domain.TokenSubject
	audience domain.ResourceAudience
	scopes   domain.ScopeSet
	// everyScope: the app named no scope. badScope: what it named is malformed.
	everyScope, badScope bool
}

func newSystemUserTokenRequest(assertion TokenAssertion, resource, scope string) systemUserTokenRequest {
	r := systemUserTokenRequest{app: assertion.App, everyScope: scope == ""}
	r.subject, _ = domain.SystemUserSubject(assertion.Subject)
	r.audience, _ = domain.NewResourceAudience(resource)
	scopes, err := domain.ParseScopeSet(scope)
	r.scopes, r.badScope = scopes, err != nil
	return r
}

// usableScopes are those the system user can use at the API now, one at least. Otherwise it returns
// ErrSystemUserNotUsable, ErrUnknownResource or ErrScopeNotAssigned.
func (r systemUserTokenRequest) usableScopes(ctx context.Context, systemUsers SystemUserPort, apis APIPort) (domain.ScopeSet, error) {
	if r.subject.IsZero() {
		return domain.ScopeSet{}, ErrSystemUserNotUsable
	}
	systemUser, err := systemUsers.Find(ctx, r.subject.String())
	switch {
	case err != nil:
		return domain.ScopeSet{}, err
	case systemUser == nil || systemUser.App != r.app.String() || !systemUser.Active:
		return domain.ScopeSet{}, ErrSystemUserNotUsable
	case r.audience.IsZero():
		return domain.ScopeSet{}, ErrUnknownResource
	}
	api, err := apis.IDOf(ctx, r.audience.String())
	switch {
	case err != nil:
		return domain.ScopeSet{}, err
	case api == "":
		return domain.ScopeSet{}, ErrUnknownResource
	}
	usable, err := scopeSet(systemUser.Scopes[api])
	switch {
	case err != nil:
		return domain.ScopeSet{}, err
	case usable.IsEmpty():
		return domain.ScopeSet{}, ErrScopeNotAssigned
	}
	return usable, nil
}

func scopeSet(names []string) (domain.ScopeSet, error) {
	scopes := make([]domain.Scope, len(names))
	var errs []error
	for i, name := range names {
		var err error
		scopes[i], err = domain.NewScope(name)
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil {
		return domain.ScopeSet{}, err
	}
	return domain.NewScopeSet(scopes...)
}

// refused returns err once it is recorded, if it refuses the request, or why it cannot be recorded.
func (r systemUserTokenRequest) refused(ctx context.Context, err error, auditLog AuditLogPort) error {
	part := refusedPart(err)
	if part == "" {
		return err
	}
	if failure := auditLog.Record(ctx, r.denied(part)); failure != nil {
		return failure
	}
	return err
}

// refusedPart names, for the audit log, the part of the request that err refuses; "" if err is no refusal.
func refusedPart(err error) string {
	switch {
	case errors.Is(err, ErrSystemUserNotUsable):
		return "sub"
	case errors.Is(err, ErrUnknownResource):
		return "resource"
	case errors.Is(err, ErrScopeNotAssigned):
		return "scope"
	}
	return ""
}

func systemUserTokenIssued(token domain.StandardAccessToken) audit.Event {
	id := token.Subject().String()
	return audit.Event{
		Actor: audit.Actor{Type: audit.SystemUser, ID: id}, Action: actionIssueSystemUserToken,
		Target: &audit.Target{Type: "system_users", ID: id}, Result: audit.Success,
		Details: map[string]any{
			"jti": token.JWTID().String(), "client_id": token.Client().String(), "sub": id,
			"aud": token.Audience().String(), "scope": token.Scopes().String(),
		},
	}
}

// denied has no system user as its actor: the app only named one, which may not be its own.
func (r systemUserTokenRequest) denied(refused string) audit.Event {
	var target *audit.Target
	if !r.subject.IsZero() {
		target = &audit.Target{Type: "system_users", ID: r.subject.String()}
	}
	return audit.Event{
		Actor: audit.AnonymousActor, Action: actionIssueSystemUserToken, Target: target,
		Result: audit.Denied, Reason: audit.ReasonNotAllowed,
		Details: map[string]any{
			"client_id": r.app.String(), "sub": r.subject.String(), "aud": r.audience.String(), "scope": r.scopes.String(), "refused": refused,
		},
	}
}
