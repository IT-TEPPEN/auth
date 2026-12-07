package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Refusals for lack of permission are recorded where errors become HTTP responses, from the
// audit.Denial a use case returns (ADR-012). These rules keep every refusal labelled:
//   - a use case never returns an ErrNotAllowed* error bare, only through audit.Deny;
//   - a 403 in an errmap maps an ErrNotAllowed* error, unless forbiddenExempt says why not.

// forbiddenExempt lists 403s that are not refusals for lack of permission. Keys are "<context>.<error>".
var forbiddenExempt = map[string]string{
	"session.ErrNotInitialized": "権限ではなく、ユーザー情報がまだ登録されていない（他アプリ用のトークン）",
}

func isNotAllowed(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name, strings.HasPrefix(x.Name, "ErrNotAllowed")
	case *ast.SelectorExpr:
		return x.Sel.Name, strings.HasPrefix(x.Sel.Name, "ErrNotAllowed")
	}
	return "", false
}

// bareRefusals returns the lines that return an ErrNotAllowed* error without audit.Deny.
func bareRefusals(fset *token.FileSet, f *ast.File) []string {
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		for _, r := range ret.Results {
			if name, ok := isNotAllowed(r); ok {
				out = append(out, fmt.Sprintf("%s:%d %s", filepath.Base(fset.Position(ret.Pos()).Filename), fset.Position(ret.Pos()).Line, name))
			}
		}
		return true
	})
	return out
}

// unlabelledForbidden returns the errors an errmap answers with 403 that are not ErrNotAllowed*.
func unlabelledForbidden(f *ast.File) []string {
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		var errExpr ast.Expr
		forbidden := false
		for _, el := range lit.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, _ := kv.Key.(*ast.Ident)
			switch {
			case key == nil:
			case key.Name == "Err":
				errExpr = kv.Value
			case key.Name == "Status":
				if sel, ok := kv.Value.(*ast.SelectorExpr); ok && sel.Sel.Name == "StatusForbidden" {
					forbidden = true
				}
			}
		}
		if forbidden && errExpr != nil {
			if name, ok := isNotAllowed(errExpr); !ok {
				if name == "" {
					name = fmt.Sprintf("%T", errExpr)
				}
				out = append(out, name)
			}
		}
		return true
	})
	return out
}

func TestRefusalsAreRecorded(t *testing.T) {
	seen := map[string]bool{}
	checked := 0
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) {
			continue
		}
		useCase := w.layer == "app" && w.sub == "usecase"
		errmap := w.layer == "httpapi" && w.sub == "errmap"
		if !useCase && !errmap {
			continue
		}
		for _, name := range p.GoFiles {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			checked++
			if useCase {
				for _, r := range bareRefusals(fset, f) {
					t.Errorf("%s/%s: 権限がないエラーは audit.Deny で包んで返してください（403 を監査ログに残すため。ADR-012）", w.top, r)
				}
				continue
			}
			for _, e := range unlabelledForbidden(f) {
				key := w.top + "." + e
				seen[key] = true
				if _, ok := forbiddenExempt[key]; !ok {
					t.Errorf("%s: 403 を返す %s は ErrNotAllowed で始まる名前にして、ユースケースで audit.Deny を使ってください。"+
						"権限で断るのでなければ、理由を forbiddenExempt に書いてください（ADR-012）", w.top, e)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no use case or errmap found; is the package layout changed?")
	}
	for key := range forbiddenExempt {
		if !seen[key] {
			t.Errorf("forbiddenExempt の %s は、もう当てはまりません。消してください", key)
		}
	}
}

func TestRefusalRulesDetectViolations(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", `package usecase
func (s *Service) Bare() error            { return ErrNotAllowedAdd }
func (s *Service) Pair() (*X, error)       { return nil, app.ErrNotAllowedRemove }
func (s *Service) Labelled() error         { return audit.Deny(ErrNotAllowedAdd, actionCreate, nil) }
func (s *Service) Other() error            { return ErrNotFound }
var codes = []httpx.ErrorCode{
	{Err: app.ErrNotAllowedAdd, Status: http.StatusForbidden},
	{Err: app.ErrNotInitialized, Status: http.StatusForbidden},
	{Err: domain.ErrNotFound, Status: http.StatusNotFound},
}
`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := bareRefusals(fset, f), []string{"x.go:2 ErrNotAllowedAdd", "x.go:3 ErrNotAllowedRemove"}; !slices.Equal(got, want) {
		t.Errorf("bareRefusals = %v, want %v", got, want)
	}
	if got, want := unlabelledForbidden(f), []string{"ErrNotInitialized"}; !slices.Equal(got, want) {
		t.Errorf("unlabelledForbidden = %v, want %v", got, want)
	}
}
