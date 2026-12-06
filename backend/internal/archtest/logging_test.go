package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"testing"
)

// Logging rules of ADR-012: every line goes through log/slog (platform/logging adds the request
// ID and the actor, and the request log writes only its allowlist), and secret values print as
// [REDACTED].

// gin's own loggers write the whole URL, query string included.
var ginLoggers = map[string]bool{
	"Logger": true, "LoggerWithConfig": true, "LoggerWithFormatter": true, "LoggerWithWriter": true, "Default": true,
}

// loggingViolations lists the standard "log" package and gin's loggers used in f.
func loggingViolations(f *ast.File) []string {
	var out []string
	ginName := ""
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		switch path {
		case "log":
			out = append(out, `import "log"`)
		case "github.com/gin-gonic/gin":
			ginName = "gin"
			if imp.Name != nil {
				ginName = imp.Name.Name
			}
		}
	}
	if ginName == "" {
		return out
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == ginName && ginLoggers[sel.Sel.Name] {
				out = append(out, "gin."+sel.Sel.Name)
			}
		}
		return true
	})
	return out
}

func TestLoggingGoesThroughSlog(t *testing.T) {
	for _, p := range listPackages(t) {
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range loggingViolations(f) {
				t.Errorf("%s が %s を使っています（log/slog を使ってください。ADR-012）", path, v)
			}
		}
	}
}

// redactingMethods make fmt, encoding/json and log/slog print a secret as [REDACTED].
var redactingMethods = []string{"String", "GoString", "LogValue", "MarshalJSON"}

// methodsByType collects the methods declared in files, by receiver type name.
func methodsByType(files []*ast.File) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 {
				continue
			}
			recv := fn.Recv.List[0].Type
			if star, ok := recv.(*ast.StarExpr); ok {
				recv = star.X
			}
			if id, ok := recv.(*ast.Ident); ok {
				if out[id.Name] == nil {
					out[id.Name] = map[string]bool{}
				}
				out[id.Name][fn.Name.Name] = true
			}
		}
	}
	return out
}

// unredactedSecrets lists the types with Reveal (they hold a secret) that lack a redacting method.
func unredactedSecrets(files []*ast.File) []string {
	var out []string
	for typ, methods := range methodsByType(files) {
		if !methods["Reveal"] {
			continue
		}
		for _, m := range redactingMethods {
			if !methods[m] {
				out = append(out, typ+"."+m)
			}
		}
	}
	sort.Strings(out)
	return out
}

func TestSecretsAreRedacted(t *testing.T) {
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || w.layer != "domain" {
			continue
		}
		var files []*ast.File
		for _, name := range p.GoFiles {
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		for _, m := range unredactedSecrets(files) {
			t.Errorf("%s の %s がありません（Reveal を持つ型は、秘密の値を [REDACTED] として出す。ADR-012）", p.ImportPath, m)
		}
	}
}

func TestLoggingRulesDetectViolations(t *testing.T) {
	parse := func(src string) *ast.File {
		t.Helper()
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}

	got := loggingViolations(parse(`package x
import (
	"log"
	g "github.com/gin-gonic/gin"
)
func f() { log.Print(1); _ = g.Default(); g.New().Use(g.LoggerWithConfig(g.LoggerConfig{})); _ = g.Recovery() }`))
	if want := []string{`import "log"`, "gin.Default", "gin.LoggerWithConfig"}; !slices.Equal(got, want) {
		t.Errorf("loggingViolations = %v, want %v", got, want)
	}
	if got := loggingViolations(parse(`package x
import "log/slog"
func f() { slog.Info("ok") }`)); len(got) != 0 {
		t.Errorf("loggingViolations = %v, want none", got)
	}

	files := []*ast.File{
		parse(`package value
type Key struct{ v string }
func (k Key) Reveal() string { return k.v }
func (k Key) String() string { return "" }
type Name struct{ v string }
func (n Name) String() string { return n.v }`),
		parse(`package value
func (k *Key) LogValue() slog.Value { return slog.Value{} }`),
	}
	if got, want := unredactedSecrets(files), []string{"Key.GoString", "Key.MarshalJSON"}; !slices.Equal(got, want) {
		t.Errorf("unredactedSecrets = %v, want %v", got, want)
	}
}
