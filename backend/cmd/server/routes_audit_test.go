package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// routeAudit says, for every route, what it writes to the audit log (ADR-012). A new route fails
// TestEveryRouteDecidesItsAuditRecord until it is added here, so that whoever adds an API decides
// what to record. Whether the use case really records is checked by internal/archtest
// (TestUseCasesRecordWrites) and the integration tests.
//
// GET routes are listed too: GET /api/auth/validate-code changes data.
var routeAudit = map[string]auditing{
	"POST /api/auth/sign-in":            records("auth:sign_in", "users:lock"),
	"DELETE /api/auth/sign-in":          records("auth:sign_out"),
	"DELETE /api/tokens/my/key/:key_id": records("sessions:delete"),

	"POST /api/auth/refresh":   exempt("トークンの更新。サインインの記録（auth:sign_in）に含める"),
	"POST /api/tokens":         exempt("他アプリ用のトークンの発行。サインインの記録（auth:sign_in）に含める"),
	"POST /api/tokens/refresh": exempt("他アプリ用のトークンの更新。サインインの記録（auth:sign_in）に含める"),

	"POST /api/auth/sign-up":                         records("users:create"),
	"POST /api/auth/users":                           records("users:create"),
	"POST /api/auth/validate-code":                   records("users:send_verification_code"),
	"POST /api/auth/validate-email":                  records("users:verify_email"),
	"POST /api/auth/reset-password-send-url":         records("users:request_password_reset"),
	"GET /api/auth/validate-code":                    records("users:open_password_link"),
	"POST /api/auth/reset-password":                  records("users:set_password"),
	"PATCH /api/auth/password":                       records("users:change_password"),
	"POST /api/users":                                records("users:register_profile"),
	"PATCH /api/users":                               records("users:update_profile"),
	"PATCH /api/users/:id/admin/:is_admin":           records("users:grant_admin", "users:revoke_admin"),
	"PATCH /api/users/:id/active/:is_active":         records("users:deactivate", "users:reactivate", "system_users:deactivate"),
	"DELETE /api/users/:id":                          records("users:delete", "system_users:delete", "system_users:remove_manager"),
	"POST /api/organizations/:id/members":            records("users:assign_organization"),
	"DELETE /api/organizations/:id/members/:user_id": records("users:unassign_organization"),

	"POST /api/organizations":                              records("organizations:create"),
	"DELETE /api/organizations/:id":                        records("organizations:delete"),
	"POST /api/sites":                                      records("sites:create"),
	"DELETE /api/sites/:id":                                records("sites:delete"),
	"POST /api/v3/system-users":                            records("system_users:create"),
	"PATCH /api/v3/system-users/:id":                       records("system_users:update", "system_users:deactivate", "system_users:reactivate"),
	"DELETE /api/v3/system-users/:id":                      records("system_users:delete"),
	"POST /api/v3/system-users/:id/managers":               records("system_users:add_manager"),
	"DELETE /api/v3/system-users/:id/managers/:account_id": records("system_users:remove_manager"),

	"GET /":                                                       readOnly,
	"GET /health":                                                 readOnly,
	"GET /api/health-check":                                       readOnly,
	"GET /docs":                                                   readOnly,
	"GET /docs/oauth2-redirect":                                   readOnly,
	"GET /redoc":                                                  readOnly,
	"GET /openapi.json":                                           readOnly,
	"GET /api/auth/sign-in":                                       readOnly,
	"GET /api/auth/sign-in-from-token":                            readOnly,
	"GET /api/ogp":                                                readOnly,
	"GET /api/organizations":                                      records("organizations:read"),
	"GET /api/organizations/:id":                                  records("organizations:read"),
	"GET /api/organizations/:id/children":                         records("organizations:read"),
	"GET /api/organizations/:id/members":                          records("organizations:read"),
	"GET /api/organizations/:id/parents":                          records("organizations:read"),
	"GET /api/sites":                                              records("sites:read"),
	"GET /api/tokens":                                             records("sessions:list_all"),
	"GET /api/audit-events":                                       records("audit_events:list"),
	"GET /api/audit-events/export":                                records("audit_events:export"),
	"GET /api/v3/audit-events":                                    records("audit_events:list"),
	"GET /api/v3/audit-events/export":                             records("audit_events:export"),
	"GET /api/v3/signing-keys":                                    records("signing_keys:list"),
	"POST /api/v3/signing-keys/:kid/revoke":                       records("signing_keys:revoke", "signing_keys:create"),
	"POST /api/v3/signing-keys/rotate":                            records("signing_keys:rotate", "signing_keys:create"),
	"GET /api/v3/apis":                                            readOnly,
	"GET /api/v3/apis/:id":                                        readOnly,
	"POST /api/v3/apis":                                           records("apis:create"),
	"PATCH /api/v3/apis/:id":                                      records("apis:update"),
	"PUT /api/v3/apis/:id/token-grant-receiver":                   records("apis:approve_token_grant_receiver"),
	"DELETE /api/v3/apis/:id/token-grant-receiver":                records("apis:withdraw_token_grant_receiver"),
	"GET /api/v3/apps":                                            readOnly,
	"GET /api/v3/apps/:id":                                        records("apps:read"),
	"POST /api/v3/apps":                                           records("apps:create"),
	"PATCH /api/v3/apps/:id":                                      records("apps:update"),
	"POST /api/v3/apps/:id/owners":                                records("apps:add_owner"),
	"DELETE /api/v3/apps/:id/owners/:account_id":                  records("apps:remove_owner"),
	"GET /api/v3/apps/:id/grants":                                 records("grants:read"),
	"POST /api/v3/apps/:id/grants":                                records("grants:request"),
	"GET /api/v3/apis/:id/grants":                                 records("grants:read"),
	"POST /api/v3/grants/:id/approve":                             records("grants:approve"),
	"POST /api/v3/grants/:id/reject":                              records("grants:reject"),
	"DELETE /api/v3/grants/:id":                                   records("grants:revoke"),
	"GET /api/v3/approval-requests":                               records("apps:read_approval_requests"),
	"POST /api/v3/apps/:id/approval-requests":                     records("apps:request_approval"),
	"POST /api/v3/apps/:id/approval-requests/:request_id/approve": records("apps:approve"),
	"POST /api/v3/apps/:id/approval-requests/:request_id/reject":  records("apps:reject_approval"),
	"DELETE /api/v3/apps/:id/approval":                            records("apps:withdraw_approval"),
	"GET /api/v3/apps/:id/sso":                                    records("apps:read"),
	"POST /api/v3/apps/:id/sso":                                   records("apps:create_sso"),
	"PATCH /api/v3/apps/:id/sso":                                  records("apps:update_sso"),
	"POST /oauth2/token":                                          records("system_user_tokens:issue"),
	"POST /api/v3/apps/:id/sso/client-secrets":                    records("apps:issue_client_secret"),
	"PATCH /api/v3/apps/:id/sso/client-secrets/:secret_id":        records("apps:enable_client_secret", "apps:disable_client_secret"),
	"DELETE /api/v3/apps/:id/sso/client-secrets/:secret_id":       records("apps:remove_client_secret"),
	"GET /oauth2/authorize":                                       exempt("認可コードを出すだけ。トークンに換えたとき（POST /oauth2/token）に残す"),
	"POST /oauth2/authorize":                                      exempt("GET /oauth2/authorize に回すだけ"),
	"GET /oauth2/logout":                                          records("auth:sign_out"),
	"GET /oauth2/userinfo":                                        exempt("本人の情報を読むだけ。どのアプリにどのスコープを渡したかは、トークンを出したとき（user_tokens:issue）に残す"),
	"POST /oauth2/userinfo":                                       exempt("本人の情報を読むだけ。どのアプリにどのスコープを渡したかは、トークンを出したとき（user_tokens:issue）に残す"),
	"GET /oauth2/authorize/callback":                              exempt("認可コードを出すだけ。トークンに換えたとき（POST /oauth2/token）に残す"),
	"POST /api/v3/apps/:id/stop":                                  records("apps:stop"),
	"POST /api/v3/apps/:id/resume":                                records("apps:resume"),
	"GET /api/v3/authorized-apps":                                 exempt("自分の代わりに動けるアプリを読むだけ"),
	"DELETE /api/v3/authorized-apps/:id":                          records("apps:revoke_consent", "user_tokens:stop"),
	"GET /api/v3/authorization-requests/:id":                      exempt("読むだけ。サインインした人なら誰でも見られる"),
	"POST /api/v3/authorization-requests/:id/allow":               records("apps:consent"),
	"POST /api/v3/authorization-requests/:id/refuse":              exempt("アプリに何も渡さずに認可リクエストを閉じるだけ"),
	"POST /oauth2/key-status":                                     exempt("アプリが自分の鍵の承認を問い合わせるだけ。申し込み・承認・断りの記録で分かる"),
	"GET /api/v3/groups":                                          readOnly,
	"GET /api/v3/system-users":                                    readOnly,
	"GET /api/v3/system-users/:id":                                records("system_users:read"),
	"GET /api/v3/system-users/:id/assignable-scopes":              records("system_users:read"),
	"GET /api/v3/groups/:id":                                      records("groups:read"),
	"POST /api/v3/groups":                                         records("groups:create"),
	"PATCH /api/v3/groups/:id":                                    records("groups:update"),
	"DELETE /api/v3/groups/:id":                                   records("groups:delete"),
	"POST /api/v3/groups/:id/members":                             records("groups:add_member"),
	"DELETE /api/v3/groups/:id/members/:account_id":               records("groups:remove_member", "groups:remove_manager"),
	"POST /api/v3/groups/:id/managers":                            records("groups:add_member", "groups:add_manager"),
	"DELETE /api/v3/groups/:id/managers/:account_id":              records("groups:remove_manager"),
	"POST /api/v3/groups/:id/system-users":                        records("groups:add_system_user"),
	"DELETE /api/v3/groups/:id/system-users/:system_user_id":      records("groups:remove_system_user"),
	"GET /api/v3/secrets":                                         readOnly,
	"GET /api/v3/secret-kinds":                                    readOnly,
	"GET /api/v3/secrets/:id":                                     records("secrets:read"),
	"POST /api/v3/secrets":                                        records("secrets:create"),
	"POST /api/v3/secrets/:id/versions":                           records("secrets:replace"),
	"PATCH /api/v3/secrets/:id":                                   records("secrets:update"),
	"POST /api/v3/secrets/:id/rotate":                             records("secrets:rotate"),
	"POST /api/v3/secrets/:id/suspend":                            records("secrets:suspend"),
	"POST /api/v3/secrets/:id/resume":                             records("secrets:resume"),
	"DELETE /api/v3/secrets/:id":                                  records("secrets:delete"),
	"PUT /api/v3/secrets/:id/shares/:group_id":                    records("secrets:share"),
	"DELETE /api/v3/secrets/:id/shares/:group_id":                 records("secrets:unshare"),
	"POST /api/v3/secrets/:id/take-out":                           records("secrets:take_out"),
	"POST /api/v3/secrets/take-out":                               records("secrets:take_out"),
	"GET /api/v3/openapi.json":                                    readOnly,
	"GET /api/tokens/jwks":                                        readOnly,
	"GET /.well-known/jwks.json":                                  readOnly,
	"GET /.well-known/openid-configuration":                       readOnly,
	"GET /api/tokens/my":                                          readOnly,
	"GET /api/users":                                              records("users:read"),
	"GET /api/users/:id":                                          records("users:read"),
}

// auditing is one of: the actions recorded, a reason for not recording, the version that will
// record, or nothing to record because the route changes no data.
type auditing struct {
	actions         []string
	exempt, planned string
}

var readOnly = auditing{}

func records(actions ...string) auditing { return auditing{actions: actions} }
func exempt(reason string) auditing      { return auditing{exempt: reason} }
func planned(in string) auditing         { return auditing{planned: in} }

func TestEveryRouteDecidesItsAuditRecord(t *testing.T) {
	routes := httpx.Routes(newRouter(everySwitchOn, services{}))
	if len(routes) == 0 {
		t.Fatal("no routes")
	}
	served := map[string]bool{}
	for _, r := range routes {
		// HEAD never changes data.
		if strings.HasPrefix(r, "GET /static") || strings.HasPrefix(r, "HEAD ") {
			continue
		}
		served[r] = true
		if _, ok := routeAudit[r]; !ok {
			t.Errorf("%s を routeAudit に足してください（監査ログに何を書くか、書かないなら理由。ADR-012）", r)
		}
	}
	for r := range routeAudit {
		if !served[r] {
			t.Errorf("routeAudit の %s は、もうありません。消してください", r)
		}
	}
}

// The actions named here are the ones the use cases define, so that the table cannot drift.
func TestRouteAuditActionsExist(t *testing.T) {
	defined := useCaseActions(t)
	if len(defined) == 0 {
		t.Fatal("no action constants found")
	}
	for r, a := range routeAudit {
		for _, action := range a.actions {
			if !defined[action] {
				t.Errorf("%s: 操作 %q を定義しているユースケースがありません", r, action)
			}
		}
	}
}

// useCaseActions collects the string constants named action* in the contexts' use cases.
func useCaseActions(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("../../internal/*/app/*.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			gen, ok := d.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, name := range vs.Names {
					if !strings.HasPrefix(name.Name, "action") || i >= len(vs.Values) {
						continue
					}
					if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if v, err := strconv.Unquote(lit.Value); err == nil {
							out[v] = true
						}
					}
				}
			}
		}
	}
	return out
}

// docs/audit-log.md is what admins read to understand the audit log, so it lists every action.
func TestAuditActionsAreDocumented(t *testing.T) {
	doc, err := os.ReadFile("../../../docs/audit-log.md")
	if err != nil {
		t.Fatal(err)
	}
	for action := range useCaseActions(t) {
		if !strings.Contains(string(doc), "`"+action+"`") {
			t.Errorf("docs/audit-log.md に %s がありません", action)
		}
	}
}
