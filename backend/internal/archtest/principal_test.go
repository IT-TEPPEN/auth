package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"testing"
)

// Who makes a request comes only from its token. A context asked by another one takes the plain ID of
// whom to record, and leaves the permission to the caller; were the caller to make up an
// administrator, a use case for people would answer it, and changing a screen would change what the
// caller decides.
const principalMaker = module + "/internal/session/httpapi/internal/handler"

const principalPackage = module + "/internal/platform/principal"

// madePrincipals lists the calls that make a principal.
func madePrincipals(fset *token.FileSet, file *ast.File) []int {
	name := ""
	for _, imp := range file.Imports {
		if imp.Path.Value == `"`+principalPackage+`"` {
			name = "principal"
			if imp.Name != nil {
				name = imp.Name.Name
			}
		}
	}
	var lines []int
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || (sel.Sel.Name != "User" && sel.Sel.Name != "SystemUser") {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && name != "" && id.Name == name {
			lines = append(lines, fset.Position(sel.Pos()).Line)
		}
		return true
	})
	return lines
}

// namedActors lists the inputs given an ActorID: those of the use cases that check no permission.
func namedActors(fset *token.FileSet, file *ast.File) []int {
	var lines []int
	ast.Inspect(file, func(n ast.Node) bool {
		if kv, ok := n.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "ActorID" {
				lines = append(lines, fset.Position(kv.Pos()).Line)
			}
		}
		return true
	})
	return lines
}

func TestPrincipalsComeFromTheRequest(t *testing.T) {
	made := false
	for _, p := range listPackages(t) {
		if p.ImportPath == principalPackage+"/principaltest" {
			continue
		}
		at, _ := locate(p.ImportPath)
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			lines := madePrincipals(fset, f)
			if p.ImportPath == principalMaker {
				made = made || len(lines) > 0
			} else {
				for _, line := range lines {
					t.Errorf("%s:%d が操作する人（principal）を作っています。ほかのコンテキストに頼むときは、権限を確かめないユースケースを使い、記録する人の ID を渡してください", path, line)
				}
			}
			if at.layer == "httpapi" {
				for _, line := range namedActors(fset, f) {
					t.Errorf("%s:%d が ActorID を渡しています。権限を確かめないユースケースなので、HTTP からは呼べません（Actor を取るものを使ってください）", path, line)
				}
			}
		}
	}
	if !made {
		t.Errorf("%s が principal を作っていません。作る場所が変わったなら、principalMaker を直してください", principalMaker)
	}
}

func TestPrincipalRuleDetectsViolations(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", `package x
import who "`+principalPackage+`"
func a() { who.User(1, true) }
func b() { who.SystemUser("x") }
func c() { make := who.User; make(1, true) }
func d(p who.Principal) { other.User(1); _ = who.Anonymous }
func e() { run(app.Input{ActorID: 1}); run(app.Input{Actor: p}) }`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if got := madePrincipals(fset, f); !slices.Equal(got, []int{3, 4, 5}) {
		t.Errorf("made = %v", got)
	}
	if got := namedActors(fset, f); !slices.Equal(got, []int{7}) {
		t.Errorf("named = %v", got)
	}
}
