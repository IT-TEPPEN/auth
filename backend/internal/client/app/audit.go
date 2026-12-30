package app

import (
	"fmt"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Audit log actions of the client context (ADR-012).
const (
	actionCreateAPI = "apis:create"
	actionUpdateAPI = "apis:update"

	actionApproveTokenGrantReceiver  = "apis:approve_token_grant_receiver"
	actionWithdrawTokenGrantReceiver = "apis:withdraw_token_grant_receiver"

	actionCreateApp   = "apps:create"
	actionUpdateApp   = "apps:update"
	actionAddOwner    = "apps:add_owner"
	actionRemoveOwner = "apps:remove_owner"
	// actionReadApp is recorded only when refused.
	actionReadApp = "apps:read"

	actionGiveConsent   = "apps:consent"
	actionRevokeConsent = "apps:revoke_consent"

	actionCreateSSO = "apps:create_sso"
	actionUpdateSSO = "apps:update_sso"

	actionIssueClientSecret   = "apps:issue_client_secret"
	actionEnableClientSecret  = "apps:enable_client_secret"
	actionDisableClientSecret = "apps:disable_client_secret"
	actionRemoveClientSecret  = "apps:remove_client_secret"

	actionRequestApproval  = "apps:request_approval"
	actionApproveApp       = "apps:approve"
	actionRejectApproval   = "apps:reject_approval"
	actionWithdrawApproval = "apps:withdraw_approval"
	actionStopApp          = "apps:stop"
	actionResumeApp        = "apps:resume"
	// actionReadApprovalRequests is recorded only when refused.
	actionReadApprovalRequests = "apps:read_approval_requests"

	actionRequestGrant = "grants:request"
	actionApproveGrant = "grants:approve"
	actionRejectGrant  = "grants:reject"
	actionRevokeGrant  = "grants:revoke"
	// actionReadGrants is recorded only when refused.
	actionReadGrants = "grants:read"
)

func apiTarget(id domain.APIID) *audit.Target {
	return &audit.Target{Type: "apis", ID: id.String()}
}

func appTarget(id domain.AppID) *audit.Target {
	return &audit.Target{Type: "apps", ID: id.String()}
}

func grantTarget(id domain.GrantID) *audit.Target {
	return &audit.Target{Type: "grants", ID: id.String()}
}

// grantDetails name the grant, so that the record reads without the grant, which revoking removes.
func grantDetails(g domain.GrantFacts) map[string]any {
	return map[string]any{"app_id": g.App.String(), "api_id": g.API.String(), "scope": g.Scope.String(), "mode": g.Mode.String()}
}

func grantEvent(by domain.AccountID, action string, g domain.GrantFacts, details map[string]any) audit.Event {
	return audit.Event{Actor: audit.UserActor(by.Int64()), Action: action, Target: grantTarget(g.ID), Result: audit.Success, Details: details}
}

// scopesChanged records the scopes by their names, as they appear in tokens, and which of them
// are approved on request, each only when it changed.
func scopesChanged(before, after map[string]any, scopesBefore, scopesAfter []domain.Scope) {
	if b, a := domain.ScopeNames(scopesBefore), domain.ScopeNames(scopesAfter); !slices.Equal(b, a) {
		before["scopes"], after["scopes"] = b, a
	}
	for key, policy := range policyKeys {
		if b, a := domain.ScopeNamesOf(scopesBefore, policy), domain.ScopeNamesOf(scopesAfter, policy); !slices.Equal(b, a) {
			before[key], after[key] = b, a
		}
	}
}

// policyKeys name, in the details, the scopes of each policy that approves without anyone.
var policyKeys = map[string]domain.GrantPolicy{
	"on_request_scopes":                 domain.OnRequest,
	"on_request_by_approved_app_scopes": domain.OnRequestByApprovedApp,
}

func AuditEventOf(event domain.Event) (audit.Event, error) {
	switch e := event.(type) {
	case domain.APIRegistered:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{
				"app_id": e.App.String(), "scopes": domain.ScopeNames(e.Scopes),
				"on_request_scopes":                 domain.ScopeNamesOf(e.Scopes, domain.OnRequest),
				"on_request_by_approved_app_scopes": domain.ScopeNamesOf(e.Scopes, domain.OnRequestByApprovedApp),
			},
		}, nil
	case domain.APIChanged:
		// Only what changed.
		before, after := map[string]any{}, map[string]any{}
		if e.NameBefore != e.NameAfter {
			before["name"], after["name"] = e.NameBefore.String(), e.NameAfter.String()
		}
		if e.DescriptionBefore != e.DescriptionAfter {
			before["description"], after["description"] = e.DescriptionBefore.String(), e.DescriptionAfter.String()
		}
		scopesChanged(before, after, e.ScopesBefore, e.ScopesAfter)
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionUpdateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"before": before, "after": after},
		}, nil
	case domain.SelfAPICreated:
		return audit.Event{
			Actor: audit.SystemActor, Action: actionCreateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{
				"scopes": domain.ScopeNames(e.Scopes), "on_request_scopes": domain.ScopeNamesOf(e.Scopes, domain.OnRequest),
				"on_request_by_approved_app_scopes": domain.ScopeNamesOf(e.Scopes, domain.OnRequestByApprovedApp),
			},
		}, nil
	case domain.SelfAPIChanged:
		// Only what changed. Names and descriptions are not recorded: they carry no permission.
		before, after := map[string]any{}, map[string]any{}
		scopesChanged(before, after, e.ScopesBefore, e.ScopesAfter)
		return audit.Event{
			Actor: audit.SystemActor, Action: actionUpdateAPI, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"before": before, "after": after},
		}, nil
	case domain.TokenGrantReceiverApproved:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionApproveTokenGrantReceiver, Target: apiTarget(e.API), Result: audit.Success,
			Details: map[string]any{"authorization_details_types": domain.AuthorizationDetailsTypeStrings(e.Types)},
		}, nil
	case domain.TokenGrantReceiverWithdrawn:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionWithdrawTokenGrantReceiver, Target: apiTarget(e.API), Result: audit.Success,
		}, nil
	case domain.AppCreated:
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionCreateApp, Target: appTarget(e.App), Result: audit.Success,
			Details: map[string]any{"name": e.Name.String(), "url": e.URL.String()},
		}, nil
	case domain.AppChanged:
		// Only what changed.
		before, after := map[string]any{}, map[string]any{}
		if e.NameBefore != e.NameAfter {
			before["name"], after["name"] = e.NameBefore.String(), e.NameAfter.String()
		}
		if e.DescriptionBefore != e.DescriptionAfter {
			before["description"], after["description"] = e.DescriptionBefore.String(), e.DescriptionAfter.String()
		}
		if e.URLBefore != e.URLAfter {
			before["url"], after["url"] = e.URLBefore.String(), e.URLAfter.String()
		}
		return audit.Event{
			Actor: audit.UserActor(e.By.Int64()), Action: actionUpdateApp, Target: appTarget(e.App), Result: audit.Success,
			Details: map[string]any{"before": before, "after": after},
		}, nil
	case domain.OwnerAdded:
		return ownership(e.By, actionAddOwner, e.App, e.Account), nil
	case domain.OwnerRemoved:
		return ownership(e.By, actionRemoveOwner, e.App, e.Account), nil
	case domain.AppApprovalRequested:
		return appEvent(e.By, actionRequestApproval, e.App, approvalDetails(e.Key, e.URL, e.Repository)), nil
	case domain.AppApproved:
		details := approvalDetails(e.Key, e.URL, e.Repository)
		if !e.Replaced.IsZero() {
			details["replaced_key_thumbprint"] = e.Replaced.Thumbprint()
		}
		return appEvent(e.By, actionApproveApp, e.App, details), nil
	case domain.AppApprovalRejected:
		return appEvent(e.By, actionRejectApproval, e.App, approvalDetails(e.Key, e.URL, e.Repository)), nil
	case domain.AppApprovalWithdrawn:
		return appEvent(e.By, actionWithdrawApproval, e.App, map[string]any{"key_thumbprint": e.Key.Thumbprint()}), nil
	case domain.AppStopped:
		return appEvent(e.By, actionStopApp, e.App, nil), nil
	case domain.AppResumed:
		return appEvent(e.By, actionResumeApp, e.App, nil), nil
	case domain.ConsentGiven:
		return appEvent(e.Account, actionGiveConsent, e.App, map[string]any{
			"scopes": apiScopeDetails(e.Scopes), "added_scopes": apiScopeDetails(e.Added),
		}), nil
	case domain.ConsentRevoked:
		return appEvent(e.Account, actionRevokeConsent, e.App, map[string]any{"scopes": apiScopeDetails(e.Scopes)}), nil
	case domain.SSOSettingsCreated:
		return appEvent(e.By, actionCreateSSO, e.App, map[string]any{
			"client_type":               e.ClientType.String(),
			"redirect_uris":             domain.RedirectURIStrings(e.RedirectURIs),
			"post_logout_redirect_uris": domain.RedirectURIStrings(e.PostLogoutRedirectURIs),
		}), nil
	case domain.SSOSettingsChanged:
		// Only what changed.
		before, after := map[string]any{}, map[string]any{}
		if e.ClientTypeBefore != e.ClientTypeAfter {
			before["client_type"], after["client_type"] = e.ClientTypeBefore.String(), e.ClientTypeAfter.String()
		}
		for key, uris := range map[string][2][]domain.RedirectURI{
			"redirect_uris":             {e.RedirectURIsBefore, e.RedirectURIsAfter},
			"post_logout_redirect_uris": {e.PostLogoutRedirectURIsBefore, e.PostLogoutRedirectURIsAfter},
		} {
			if b, a := domain.RedirectURIStrings(uris[0]), domain.RedirectURIStrings(uris[1]); !slices.Equal(b, a) {
				before[key], after[key] = b, a
			}
		}
		details := map[string]any{"before": before, "after": after}
		if len(e.ClientSecretsRemoved) > 0 {
			removed := make([]string, len(e.ClientSecretsRemoved))
			for i, id := range e.ClientSecretsRemoved {
				removed[i] = id.String()
			}
			details["removed_client_secrets"] = removed
		}
		return appEvent(e.By, actionUpdateSSO, e.App, details), nil
	case domain.ClientSecretIssued:
		return appEvent(e.By, actionIssueClientSecret, e.App, map[string]any{
			"client_secret_id": e.ClientSecret.String(), "name": e.Name.String(), "expires_at": e.ExpiresAt.UTC().Format(time.RFC3339),
		}), nil
	case domain.ClientSecretActiveSet:
		action := actionDisableClientSecret
		if e.Active {
			action = actionEnableClientSecret
		}
		return appEvent(e.By, action, e.App, map[string]any{"client_secret_id": e.ClientSecret.String(), "name": e.Name.String()}), nil
	case domain.ClientSecretRemoved:
		return appEvent(e.By, actionRemoveClientSecret, e.App, map[string]any{"client_secret_id": e.ClientSecret.String(), "name": e.Name.String()}), nil
	case domain.GrantRequested:
		return grantEvent(e.By, actionRequestGrant, e.Grant, grantDetails(e.Grant)), nil
	case domain.GrantApproved:
		return grantEvent(e.By, actionApproveGrant, e.Grant, grantDetails(e.Grant)), nil
	case domain.GrantApprovedByPolicy:
		details := grantDetails(e.Grant)
		details["grant_policy"] = e.Policy.String()
		return audit.Event{Actor: audit.SystemActor, Action: actionApproveGrant, Target: grantTarget(e.Grant.ID), Result: audit.Success, Details: details}, nil
	case domain.GrantRejected:
		return grantEvent(e.By, actionRejectGrant, e.Grant, grantDetails(e.Grant)), nil
	case domain.GrantRevoked:
		details := grantDetails(e.Grant)
		details["status"] = e.Status.String()
		return grantEvent(e.By, actionRevokeGrant, e.Grant, details), nil
	}
	return audit.Event{}, fmt.Errorf("監査ログに変換できない client のイベントです: %T", event)
}

func ownership(by domain.AccountID, action string, app domain.AppID, account domain.AccountID) audit.Event {
	return audit.Event{
		Actor: audit.UserActor(by.Int64()), Action: action, Target: appTarget(app), Result: audit.Success,
		Details: map[string]any{"account_id": account.Int64()},
	}
}

// approvalDetails: url is empty if the owner pasted the key.
func approvalDetails(key domain.PublicKey, url domain.AppURL, repository domain.RepositoryURL) map[string]any {
	return map[string]any{"key_thumbprint": key.Thumbprint(), "app_url": url.String(), "repository_url": repository.String()}
}

func appEvent(by domain.AccountID, action string, app domain.AppID, details map[string]any) audit.Event {
	return audit.Event{Actor: audit.UserActor(by.Int64()), Action: action, Target: appTarget(app), Result: audit.Success, Details: details}
}

func apiScopeDetails(scopes []domain.APIScope) []map[string]any {
	details := make([]map[string]any, len(scopes))
	for i, s := range scopes {
		details[i] = map[string]any{"api_id": s.API().String(), "scope": s.Name().String()}
	}
	return details
}
