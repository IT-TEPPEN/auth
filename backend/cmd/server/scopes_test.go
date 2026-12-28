package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
	"time"

	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
)

// The client context decides which scopes of the auth app's own APIs an app can be granted; the
// session context, which scope an operation or a userinfo claim needs. They do not import each other,
// so a scope that differs between them shows only here: apps would be granted it and still be refused.

// operationsOfAPI are the operations of the session context, by variable name, under the API that
// offers them.
var operationsOfAPI = map[clientdomain.APIID]map[string]sessionapp.Operation{
	clientdomain.SelfAPIID: {
		"ReadUsers":         sessionapp.ReadUsers,
		"ReadOrganizations": sessionapp.ReadOrganizations,
		"ReadSites":         sessionapp.ReadSites,
	},
	clientdomain.SecretsAPIID: {
		"TakeOutSecrets": sessionapp.TakeOutSecrets,
	},
}

// openIDScopes are OpenID Connect's own, which no API offers.
var openIDScopes = []string{"openid", "profile", "email", "offline_access"}

func TestScopesOfOwnAPIsAreTheOnesNeeded(t *testing.T) {
	needed := map[clientdomain.APIID]map[string]string{} // scope -> what needs it
	for id, operations := range operationsOfAPI {
		needed[id] = map[string]string{}
		for name, operation := range operations {
			needed[id][operation.Scope()] = name
		}
	}
	for _, scope := range sessiondomain.SupportedScopes() {
		if !slices.Contains(openIDScopes, scope) {
			needed[clientdomain.SelfAPIID][scope] = "userinfo"
		}
	}
	for id, scopes := range needed {
		api, err := clientdomain.NewSelfAPI(id, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		offered := map[string]bool{}
		for _, scope := range api.Scopes() {
			offered[scope.Name().String()] = true
			if scopes[scope.Name().String()] == "" {
				t.Errorf("%s の %s は、許可してもできることがありません（session の Operation にも userinfo にもない）", id, scope.Name())
			}
		}
		for scope, by := range scopes {
			if !offered[scope] {
				t.Errorf("%s に要る %s が、%s のスコープ（client の selfAPIs）にありません。アプリに許可できません", by, scope, id)
			}
		}
	}
}

// TestEveryOperationHasAnAPI finds the operations in the code, so that a new one cannot be left out
// of operationsOfAPI.
func TestEveryOperationHasAnAPI(t *testing.T) {
	listed := map[string]bool{}
	for _, operations := range operationsOfAPI {
		for name := range operations {
			listed[name] = true
		}
	}
	f, err := parser.ParseFile(token.NewFileSet(), "../../internal/session/app/operation.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	declared := 0
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for _, name := range spec.Names {
			declared++
			if !listed[name.Name] {
				t.Errorf("操作 %s を、それを持つ API と一緒に operationsOfAPI に書いてください", name.Name)
			}
		}
		return false
	})
	if declared == 0 {
		t.Fatal("操作が 1 つも見つかりません")
	}
}
