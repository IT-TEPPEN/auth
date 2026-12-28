package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// ADR-007 §2: a use case is either for the outside, run by its context's httpapi, or internal, run by
// other contexts and the server itself. The name tells which, both ways:
//   - httpapi names nothing of an internal use case;
//   - a use case that its httpapi does not name is ...InternalUsecase;
//   - an internal use case takes no principal: it is not asked by a person.
const internalUsecase = "InternalUsecase"

// usecaseParts end the names of a use case and of what goes with it.
var usecaseParts = []string{"Usecase", "Deps", "Input", "Output"}

func isOfInternalUsecase(name string) bool {
	return slices.ContainsFunc(usecaseParts, func(part string) bool { return strings.HasSuffix(name, "Internal"+part) })
}

// identifiers are the names used in f, packages left out.
func identifiers(f *ast.File) map[string]bool {
	names := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			names[id.Name] = true
		}
		return true
	})
	return names
}

// declaredUsecases returns the exported use cases of f, and the internal inputs that hold a principal.
func declaredUsecases(f *ast.File) (usecases, withPrincipal []string) {
	for _, d := range f.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts := spec.(*ast.TypeSpec)
			name := ts.Name.Name
			if ast.IsExported(name) && strings.HasSuffix(name, "Usecase") {
				usecases = append(usecases, name)
			}
			if strings.HasSuffix(name, "InternalInput") && identifiers(&ast.File{Name: ts.Name, Decls: []ast.Decl{gen}})["principal"] {
				withPrincipal = append(withPrincipal, name)
			}
		}
	}
	return usecases, withPrincipal
}

// exposureViolations compares the use cases of one context with the names its httpapi uses.
func exposureViolations(usecases []string, httpapi map[string]bool) []string {
	var out []string
	for name := range httpapi {
		if isOfInternalUsecase(name) {
			out = append(out, fmt.Sprintf("httpapi が内部用の %s を使っています。外に出すなら、認可を確かめる外部用のユースケースを作ってください", name))
		}
	}
	for _, usecase := range usecases {
		if !strings.HasSuffix(usecase, internalUsecase) && !httpapi[usecase] {
			out = append(out, fmt.Sprintf("%s は httpapi から使われていません。サーバーの中だけで使うなら、名前を ...%s にしてください", usecase, internalUsecase))
		}
	}
	sort.Strings(out)
	return out
}

func TestInternalUsecasesStayInside(t *testing.T) {
	usecases := map[string][]string{}
	httpapi := map[string]map[string]bool{}
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) {
			continue
		}
		declares := w.layer == "app" && w.sub == "usecase"
		if !declares && w.layer != "httpapi" {
			continue
		}
		for _, name := range p.GoFiles {
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			if declares {
				declared, withPrincipal := declaredUsecases(f)
				usecases[w.top] = append(usecases[w.top], declared...)
				for _, input := range withPrincipal {
					t.Errorf("%s: 内部用の %s が principal を受け取っています。人から頼まれるなら外部用に、違うなら ID だけを受け取ってください", w.top, input)
				}
				continue
			}
			if httpapi[w.top] == nil {
				httpapi[w.top] = map[string]bool{}
			}
			for id := range identifiers(f) {
				httpapi[w.top][id] = true
			}
		}
	}
	if len(usecases) == 0 {
		t.Fatal("ユースケースが 1 つも見つかりません")
	}
	for context, declared := range usecases {
		for _, v := range exposureViolations(declared, httpapi[context]) {
			t.Errorf("%s: %s（ADR-007 の 2）", context, v)
		}
	}
}

func TestInternalUsecaseRuleDetectsViolations(t *testing.T) {
	parse := func(src string) *ast.File {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	usecases, withPrincipal := declaredUsecases(parse(`package usecase
type GetUsecase struct{}
type GetInput struct{ Actor principal.Principal }
type FindInternalUsecase struct{}
type FindInternalInput struct{ ID string }
type StopInternalUsecase struct{}
type StopInternalInput struct{ Actor principal.Principal }
type UnnamedUsecase struct{}`))
	if want := []string{"GetUsecase", "FindInternalUsecase", "StopInternalUsecase", "UnnamedUsecase"}; !slices.Equal(usecases, want) {
		t.Errorf("use cases = %v", usecases)
	}
	if !slices.Equal(withPrincipal, []string{"StopInternalInput"}) {
		t.Errorf("with a principal = %v", withPrincipal)
	}
	got := exposureViolations(usecases, identifiers(parse(`package handler
type h struct{ get *app.GetUsecase }
func (h h) x() { run(app.FindInternalInput{ID: "x"}) }`)))
	if len(got) != 2 || !strings.HasPrefix(got[0], "UnnamedUsecase") || !strings.Contains(got[1], "FindInternalInput") {
		t.Errorf("violations = %q", got)
	}
}
