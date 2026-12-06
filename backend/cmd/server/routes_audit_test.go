package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// routeAudit says, for every route, what it writes to the audit log (ADR-012). A new route fails
// TestEveryRouteDecidesItsAuditRecord until it is added here, so that whoever adds an API decides
// what to record. Whether the use case really records is checked by internal/archtest
// (TestUseCasesRecordWrites) and the integration tests.
//
// GET routes are listed too: GET /api/auth/validate-code changes data.
var routeAudit = map[string]auditing{
	"POST /api/auth/sign-in":            records("auth:sign_in"),
	"DELETE /api/auth/sign-in":          records("auth:sign_out"),
	"DELETE /api/tokens/my/key/:key_id": records("sessions:delete"),

	"POST /api/auth/refresh":   exempt("トークンの更新。サインインの記録（auth:sign_in）に含める"),
	"POST /api/tokens":         exempt("他アプリ用のトークンの発行。サインインの記録（auth:sign_in）に含める"),
	"POST /api/tokens/refresh": exempt("他アプリ用のトークンの更新。サインインの記録（auth:sign_in）に含める"),

	"POST /api/auth/sign-up":                         planned("1.2.0 #4"),
	"POST /api/auth/users":                           planned("1.2.0 #4"),
	"POST /api/auth/validate-code":                   planned("1.2.0 #4"),
	"POST /api/auth/validate-email":                  planned("1.2.0 #4"),
	"POST /api/auth/reset-password-send-url":         planned("1.2.0 #4"),
	"GET /api/auth/validate-code":                    planned("1.2.0 #4"),
	"POST /api/auth/reset-password":                  planned("1.2.0 #4"),
	"PATCH /api/auth/password":                       planned("1.2.0 #4"),
	"POST /api/users":                                planned("1.2.0 #4"),
	"PATCH /api/users":                               planned("1.2.0 #4"),
	"PATCH /api/users/:id/admin/:is_admin":           planned("1.2.0 #4"),
	"PATCH /api/users/:id/active/:is_active":         records("users:deactivate", "users:reactivate"),
	"POST /api/organizations/:id/members":            planned("1.2.0 #4"),
	"DELETE /api/organizations/:id/members/:user_id": planned("1.2.0 #4"),

	"POST /api/organizations":                             planned("1.2.0 #5"),
	"DELETE /api/organizations/:id":                       planned("1.2.0 #5"),
	"POST /api/sites":                                     planned("1.2.0 #5"),
	"DELETE /api/sites/:id":                               planned("1.2.0 #5"),
	"POST /api/v2/system-users":                           planned("1.2.0 #5"),
	"PATCH /api/v2/system-users/:id":                      planned("1.2.0 #5"),
	"DELETE /api/v2/system-users/:id":                     planned("1.2.0 #5"),
	"POST /api/v2/system-users/:id/application-urls":      planned("1.2.0 #5"),
	"DELETE /api/v2/system-users/:id/application-urls":    planned("1.2.0 #5"),
	"POST /api/v2/system-users/:id/access-keys":           planned("1.2.0 #5"),
	"PATCH /api/v2/system-users/:id/access-keys/:key_id":  planned("1.2.0 #5"),
	"DELETE /api/v2/system-users/:id/access-keys/:key_id": planned("1.2.0 #5"),
	"POST /api/v2/tokens":                                 planned("1.3.0（システムユーザーのトークンの発行。ADR-010）"),
	"POST /api/v2/temporary-tokens":                       planned("1.3.0（システムユーザーのトークンの発行。ADR-010）"),

	"GET /":                                            readOnly,
	"GET /health":                                      readOnly,
	"GET /api/health-check":                            readOnly,
	"GET /docs":                                        readOnly,
	"GET /docs/oauth2-redirect":                        readOnly,
	"GET /redoc":                                       readOnly,
	"GET /openapi.json":                                readOnly,
	"GET /api/auth/sign-in":                            readOnly,
	"GET /api/auth/sign-in-from-token":                 readOnly,
	"GET /api/ogp":                                     readOnly,
	"GET /api/organizations":                           readOnly,
	"GET /api/organizations/:id":                       readOnly,
	"GET /api/organizations/:id/children":              readOnly,
	"GET /api/organizations/:id/members":               readOnly,
	"GET /api/organizations/:id/parents":               readOnly,
	"GET /api/sites":                                   readOnly,
	"GET /api/tokens":                                  readOnly,
	"GET /api/tokens/jwks":                             readOnly,
	"GET /api/tokens/my":                               readOnly,
	"GET /api/users":                                   readOnly,
	"GET /api/users/:id":                               readOnly,
	"GET /api/v2/system-users":                         readOnly,
	"GET /api/v2/system-users/:id":                     readOnly,
	"GET /api/v2/system-users/:id/access-keys":         readOnly,
	"GET /api/v2/system-users/:id/access-keys/:key_id": readOnly,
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
	routes := httpx.Routes(newRouter(config.Config{}, services{}))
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
	files, err := filepath.Glob("../../internal/*/app/internal/usecase/*.go")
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
