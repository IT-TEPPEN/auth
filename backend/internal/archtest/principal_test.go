package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"testing"
)

// Who makes a request comes only from its token (ADR-007 §2). To ask another context, the server uses
// an internal use case instead of making up someone whom a use case for people would let through.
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

func TestPrincipalsComeFromTheRequest(t *testing.T) {
	made := false
	for _, p := range listPackages(t) {
		if p.ImportPath == principalPackage+"/principaltest" {
			continue
		}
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
					t.Errorf("%s:%d が操作する人（principal）を作っています。ほかのコンテキストに頼むときは、内部用のユースケース（...InternalUsecase）を使ってください。操作した人を伝えるなら、受け取った principal をそのまま渡してください", path, line)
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
func d(p who.Principal) { other.User(1); _ = who.Anonymous }`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if got := madePrincipals(fset, f); !slices.Equal(got, []int{3, 4, 5}) {
		t.Errorf("made = %v", got)
	}
}
