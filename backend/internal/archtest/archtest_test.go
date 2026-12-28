// Package archtest enforces the dependency and domain rules of ADR-007 in go test (and CI).
package archtest

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/IT-TEPPEN/auth"

// packages directly under internal that are not contexts
var nonContexts = map[string]bool{"platform": true, "archtest": true}

var layers = map[string]bool{"domain": true, "app": true, "infra": true, "httpapi": true}

type pkg struct {
	ImportPath string
	Dir        string
	GoFiles    []string
	Imports    []string
}

func listPackages(t *testing.T) []pkg {
	t.Helper()
	cmd := exec.Command("go", "list", "-json", module+"/...")
	cmd.Dir = "../.."
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list に失敗しました: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	var pkgs []pkg
	for {
		var p pkg
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

type where struct {
	top   string // directly under internal: a context, platform, ...; empty for cmd
	layer string // domain, app, infra or httpapi
	sub   string // package under the layer's internal/; empty for the layer's entry point
	depth int    // 2 for an entry point, 4 for internal/<sub>
}

func locate(importPath string) (where, bool) {
	rest, ok := strings.CutPrefix(importPath, module+"/internal/")
	if !ok {
		return where{}, false
	}
	parts := strings.Split(rest, "/")
	w := where{top: parts[0]}
	if len(parts) > 1 {
		w.layer = parts[1]
	}
	if len(parts) > 3 && parts[2] == "internal" {
		w.sub = parts[3]
	}
	w.depth = len(parts)
	return w, true
}

func isContext(top string) bool { return top != "" && !nonContexts[top] }

// allowed reports whether from may import to (both under this module's internal).
func allowed(from, to where, toPath string) bool {
	switch {
	case from.top == "platform":
		return to.top == "platform"
	case from.top == "archtest":
		return false
	}
	same := to.top == from.top
	if same && from.layer == to.layer {
		return allowedInLayer(from.layer, from.sub, to.sub)
	}
	// Other layers, including other contexts, are used only through their entry point.
	if isContext(to.top) && to.sub != "" {
		return false
	}
	switch from.layer {
	case "domain":
		return false
	case "app":
		return (same && to.layer == "domain") || appPlatform[toPath]
	case "infra":
		return (same && (to.layer == "domain" || to.layer == "app")) || to.top == "platform"
	case "httpapi":
		return (same && (to.layer == "app" || to.layer == "domain")) || to.top == "platform"
	}
	return false
}

// layerBases lists, per layer, the base packages under internal/, lowest first.
// A base may import only lower bases; any other package may import only bases.
//
//	domain:  value <- model <- others (policy, notification, repository, claims, ...)
//	app:     port <- others (usecase)
//	infra:   none (postgres, token, password, mail, ... never import each other)
//	httpapi: errmap <- others (handler)
var layerBases = map[string][]string{
	"domain":  {"value", "model"},
	"app":     {"port"},
	"infra":   {},
	"httpapi": {"errmap"},
}

// The entry point re-exports the internal packages; they never import the entry point.
func allowedInLayer(layer, from, to string) bool {
	switch {
	case from == "":
		return to != ""
	case to == "" || from == to:
		return false
	}
	bases := layerBases[layer]
	index := func(sub string) int {
		for i, b := range bases {
			if b == sub {
				return i
			}
		}
		return -1
	}
	fi, ti := index(from), index(to)
	if ti < 0 {
		return false // non-base packages never import each other
	}
	return fi < 0 || ti < fi
}

// appPlatform lists the platform packages app may use: pure helpers without I/O.
var appPlatform = map[string]bool{
	module + "/internal/platform/secret":  true,
	module + "/internal/platform/derrors": true,
	module + "/internal/platform/audit":   true,
	// principal is who makes the request (ADR-019); use cases check permissions with it.
	module + "/internal/platform/principal": true,
}

// isExternal reports whether imp is a third-party package (not the standard library or this module).
func isExternal(imp string) bool {
	return !strings.HasPrefix(imp, module) && strings.Contains(strings.Split(imp, "/")[0], ".")
}

// externalAllowed: domain and app must not depend on third-party packages, so they can never
// inspect errors (or anything else) coming from a database driver or another library.
func externalAllowed(from where) bool {
	return !isContext(from.top) || (from.layer != "domain" && from.layer != "app")
}

func TestDependencyRules(t *testing.T) {
	for _, p := range listPackages(t) {
		from, ok := locate(p.ImportPath)
		if !ok {
			continue // cmd/server is the composition root and may import anything
		}
		if isContext(from.top) && !layers[from.layer] {
			t.Errorf("%s: コンテキストの中は domain・app・infra・httpapi のどれかに置いてください", p.ImportPath)
			continue
		}
		if isContext(from.top) && !(from.depth == 2 || (from.depth == 4 && from.sub != "")) {
			t.Errorf("%s: 層の中は、入り口（層の直下）か internal/<名前> に置いてください", p.ImportPath)
			continue
		}
		for _, imp := range p.Imports {
			if isExternal(imp) && !externalAllowed(from) {
				t.Errorf("%s が外部のライブラリ %s を import しています（domain と app は外部のライブラリを使わない）", p.ImportPath, imp)
				continue
			}
			to, ok := locate(imp)
			if !ok {
				continue
			}
			if !allowed(from, to, imp) {
				t.Errorf("%s が %s を import しています（ADR-007 の依存のルールに反します）", p.ImportPath, imp)
			}
		}
	}
}

// TestRestoreOnlyFromInfra checks that Restore... (no validation) is called only from the same context's infra or domain.
func TestRestoreOnlyFromInfra(t *testing.T) {
	for _, p := range listPackages(t) {
		from, _ := locate(p.ImportPath)
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			// local import name -> context, for this file's imports of a domain
			domains := map[string]string{}
			for _, imp := range file.Imports {
				ip, _ := strconv.Unquote(imp.Path.Value)
				to, ok := locate(ip)
				if !ok || !isContext(to.top) || to.layer != "domain" || to.top == "" {
					continue
				}
				local := filepath.Base(ip)
				if imp.Name != nil {
					local = imp.Name.Name
				}
				domains[local] = to.top
			}
			ast.Inspect(file, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok || !strings.HasPrefix(sel.Sel.Name, "Restore") {
					return true
				}
				x, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				if ctx, ok := domains[x.Name]; ok && !(from.top == ctx && (from.layer == "infra" || from.layer == "domain")) {
					t.Errorf("%s が %s.%s を呼んでいます（Restore... を呼んでよいのは %s/infra だけ）", path, x.Name, sel.Sel.Name, ctx)
				}
				return true
			})
		}
	}
}

func TestRulesDetectViolations(t *testing.T) {
	p := func(path string) where {
		w, _ := locate(module + "/internal/" + path)
		return w
	}
	cases := []struct {
		from, to string
		want     bool
	}{
		{"account/app", "account/domain", true},
		{"account/app", "account/infra", false},
		{"account/app/internal/usecase", "account/domain", true},
		{"account/app/internal/usecase", "account/app/internal/port", true},
		{"account/app/internal/port", "account/app/internal/usecase", false},
		{"account/app", "account/app/internal/usecase", true},
		{"account/app/internal/usecase", "account/app", false},
		{"account/infra/internal/postgres", "account/infra/internal/password", false},
		{"account/infra/internal/mail", "account/app", true},
		{"account/infra/internal/mail", "account/app/internal/port", false},
		{"account/httpapi/internal/handler", "account/httpapi/internal/errmap", true},
		{"account/httpapi/internal/errmap", "account/httpapi/internal/handler", false},
		{"account/httpapi", "account/app/internal/usecase", false},
		{"account/domain", "account/app", false},
		{"account/infra", "account/app", true},
		{"account/httpapi", "account/infra", false},
		{"account/app", "session/app", false},
		{"session/infra", "account/domain", false},
		{"account/app", "platform/secret", true},
		{"account/app", "platform/database", false},
		{"account/app", "platform/derrors", true},
		{"account/app/internal/usecase", "platform/derrors", true},
		{"account/app/internal/usecase", "platform/principal", true},
		{"account/domain", "platform/principal", false},
		{"platform/mail", "account/domain", false},
		{"account/app", "account/domain/internal/model", false},
		{"account/infra", "account/domain/internal/value", false},
		{"account/domain", "account/domain/internal/model", true},
		{"account/domain/internal/model", "account/domain/internal/value", true},
		{"account/domain/internal/value", "account/domain/internal/model", false},
		{"account/domain/internal/model", "account/domain/internal/policy", false},
		{"account/domain/internal/policy", "account/domain/internal/model", true},
		{"account/domain/internal/policy", "account/domain/internal/notification", false},
		{"account/domain/internal/model", "account/domain", false},
		{"account/domain/internal/model", "session/domain/internal/model", false},
	}
	for _, c := range cases {
		if got := allowed(p(c.from), p(c.to), module+"/internal/"+c.to); got != c.want {
			t.Errorf("%s → %s: got %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

// TestDomainValuesBuiltByFactories checks that code outside domain never writes domain.X{...} for types with
// unexported fields. Types whose fields are all exported (inputs, snapshots, read models) are allowed.
func TestDomainValuesBuiltByFactories(t *testing.T) {
	pkgs := listPackages(t)
	containers := domainContainers(t, pkgs)

	for _, p := range pkgs {
		from, _ := locate(p.ImportPath)
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			// local import name -> context, for this file's imports of a domain entry point
			facades := map[string]string{}
			for _, imp := range file.Imports {
				ip, _ := strconv.Unquote(imp.Path.Value)
				to, ok := locate(ip)
				if !ok || !isContext(to.top) || to.layer != "domain" || to.sub != "" || len(strings.Split(ip, "/")) != len(strings.Split(module+"/internal/x/domain", "/")) {
					continue
				}
				local := "domain"
				if imp.Name != nil {
					local = imp.Name.Name
				}
				facades[local] = to.top
			}
			if from.layer == "domain" && isContext(from.top) {
				continue
			}
			zeroWithErr := zeroValuesReturnedWithError(file)
			ast.Inspect(file, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok || zeroWithErr[lit] {
					return true
				}
				sel, ok := lit.Type.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				x, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				ctx, ok := facades[x.Name]
				if !ok {
					return true
				}
				if !containers[ctx+"."+sel.Sel.Name] {
					t.Errorf("%s が %s.%s{...} を直接作っています（domain の型はファクトリー（New... など）で作ってください）", path, x.Name, sel.Sel.Name)
				}
				return true
			})
		}
	}
}

// zeroValuesReturnedWithError finds empty literals returned together with an error (return T{}, err).
// Such a zero value means "no value" and is not used by the caller.
func zeroValuesReturnedWithError(file *ast.File) map[*ast.CompositeLit]bool {
	allowed := map[*ast.CompositeLit]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		ret, ok := n.(*ast.ReturnStmt)
		if !ok || len(ret.Results) < 2 {
			return true
		}
		if last, ok := ret.Results[len(ret.Results)-1].(*ast.Ident); ok && last.Name == "nil" {
			return true // without an error, the zero value is returned as a real value
		}
		for _, r := range ret.Results[:len(ret.Results)-1] {
			if lit, ok := r.(*ast.CompositeLit); ok && len(lit.Elts) == 0 {
				allowed[lit] = true
			}
		}
		return true
	})
	return allowed
}

// domainContainers returns "context.Type" for the types exported by a domain entry point
// whose fields are all exported.
func domainContainers(t *testing.T, pkgs []pkg) map[string]bool {
	t.Helper()
	// import path.Type -> all fields exported
	structs := map[string]bool{}
	dirs := map[string]string{}
	for _, p := range pkgs {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || w.layer != "domain" {
			continue
		}
		dirs[p.ImportPath] = p.Dir
		for _, name := range p.GoFiles {
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, spec := range gen.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || ts.Assign.IsValid() {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					structs[p.ImportPath+"."+ts.Name.Name] = allFieldsExported(st)
				}
			}
		}
	}

	// follow the type aliases in the entry point
	containers := map[string]bool{}
	for path, dir := range dirs {
		w, _ := locate(path)
		if w.sub != "" {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, f := range matches {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			imports := map[string]string{}
			for _, imp := range file.Imports {
				ip, _ := strconv.Unquote(imp.Path.Value)
				imports[filepath.Base(ip)] = ip
			}
			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, spec := range gen.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					target := path + "." + ts.Name.Name // type defined in the entry point itself
					if sel, ok := ts.Type.(*ast.SelectorExpr); ok && ts.Assign.IsValid() {
						if x, ok := sel.X.(*ast.Ident); ok {
							target = imports[x.Name] + "." + sel.Sel.Name
						}
					}
					if structs[target] {
						containers[w.top+"."+ts.Name.Name] = true
					}
				}
			}
		}
	}
	return containers
}

func allFieldsExported(st *ast.StructType) bool {
	if len(st.Fields.List) == 0 {
		return false
	}
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			// embedded field: use the type name
			name := ""
			switch e := f.Type.(type) {
			case *ast.Ident:
				name = e.Name
			case *ast.SelectorExpr:
				name = e.Sel.Name
			case *ast.StarExpr:
				if id, ok := e.X.(*ast.Ident); ok {
					name = id.Name
				}
			}
			if !ast.IsExported(name) {
				return false
			}
			continue
		}
		for _, n := range f.Names {
			if !n.IsExported() {
				return false
			}
		}
	}
	return true
}

// bareTypeAllowed lists domain types that may be named basic types: result or kind enums, not values.
// Add an entry only with a reason.
var bareTypeAllowed = map[string]string{
	"account/domain/internal/value.Kind":        "kind of a validation error inside ValidationError; never stored or passed around",
	"account/domain/internal/model.CheckResult": "result of checking a verification code; only used to branch in a use case",
	"organization/domain/internal/value.Kind":   "kind of a validation error inside ValidationError; never stored or passed around",
	"client/domain/internal/value.Kind":         "kind of a validation error inside ValidationError; never stored or passed around",
	"systemuser/domain/internal/value.Kind":     "kind of a validation error inside ValidationError; never stored or passed around",
	"vault/domain/internal/value.Kind":          "kind of a validation error inside ValidationError; never stored or passed around",
	"group/domain/internal/value.Kind":          "kind of a validation error inside ValidationError; never stored or passed around",
}

var basicTypes = map[string]bool{
	"string": true, "bool": true, "byte": true, "rune": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
	"float32": true, "float64": true,
}

// bareTypes returns types defined as a named basic type (type X string), excluding aliases.
// Such types can be created by a plain conversion, X("anything"), which skips validation.
func bareTypes(file *ast.File) []string {
	var names []string
	for _, d := range file.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.TYPE {
			continue
		}
		for _, s := range g.Specs {
			ts := s.(*ast.TypeSpec)
			if id, ok := ts.Type.(*ast.Ident); ok && ts.Assign == 0 && basicTypes[id.Name] {
				names = append(names, ts.Name.Name)
			}
		}
	}
	return names
}

// TestDomainValuesAreNotBareTypes checks that domain values are structs with unexported fields, built by factories.
func TestDomainValuesAreNotBareTypes(t *testing.T) {
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || w.layer != "domain" {
			continue
		}
		rel := strings.TrimPrefix(p.ImportPath, module+"/internal/")
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, typ := range bareTypes(file) {
				if _, ok := bareTypeAllowed[rel+"."+typ]; !ok {
					t.Errorf("%s の %s は基本型の名前付けです（非公開のフィールドを持つ構造体にして、ファクトリーで作ってください）", path, typ)
				}
			}
		}
	}
}

func TestValueRulesDetectViolations(t *testing.T) {
	parse := func(src string) *ast.File {
		t.Helper()
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package x\n"+src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}

	got := bareTypes(parse("type A string\ntype B int64\ntype C = string\ntype D struct{ v string }\ntype E []string"))
	if strings.Join(got, ",") != "A,B" {
		t.Errorf("bareTypes = %v", got)
	}

	f := parse(`
func ok() (T, error)      { return domain.T{}, err }
func value() (T, error)   { return domain.T{}, nil }
func filled() (T, error)  { return domain.T{V: 1}, err }
func single() T           { return domain.T{} }`)
	allowed := zeroValuesReturnedWithError(f)
	var lits []bool
	ast.Inspect(f, func(n ast.Node) bool {
		if lit, ok := n.(*ast.CompositeLit); ok {
			lits = append(lits, allowed[lit])
		}
		return true
	})
	if want := []bool{true, false, false, false}; !slices.Equal(lits, want) {
		t.Errorf("エラーと一緒に返すゼロ値だけを許す: got %v, want %v", lits, want)
	}
}

// singletonAggregates are aggregate roots that exist once, so they have no ID of their own.
// Add an entry only with a reason (and an ADR).
var singletonAggregates = map[string]string{
	"organization/domain/internal/model.Hierarchy": "every organization as one tree; its rules span the whole tree (ADR-009)",
}

// modelTypeProblems returns exported structs in a model package that are neither entities (with an ID method)
// nor containers (all fields exported). Such types are values and belong in the value package.
func modelTypeProblems(files []*ast.File) []string {
	withID := map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "ID" {
				continue
			}
			t := fn.Recv.List[0].Type
			if star, ok := t.(*ast.StarExpr); ok {
				t = star.X
			}
			if id, ok := t.(*ast.Ident); ok {
				withID[id.Name] = true
			}
		}
	}
	var problems []string
	for _, f := range files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.TYPE {
				continue
			}
			for _, s := range g.Specs {
				ts := s.(*ast.TypeSpec)
				st, ok := ts.Type.(*ast.StructType)
				if !ok || !ts.Name.IsExported() || allFieldsExported(st) || withID[ts.Name.Name] {
					continue
				}
				problems = append(problems, ts.Name.Name)
			}
		}
	}
	return problems
}

// TestModelHoldsOnlyEntities checks that values are not placed in model (ADR-007).
func TestModelHoldsOnlyEntities(t *testing.T) {
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || w.layer != "domain" || w.sub != "model" {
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
		for _, typ := range modelTypeProblems(files) {
			if _, ok := singletonAggregates[strings.TrimPrefix(p.ImportPath, module+"/internal/")+"."+typ]; ok {
				continue
			}
			t.Errorf("%s.%s は ID を持たない値です。value に置いてください（エンティティなら ID メソッドを持たせてください）", p.ImportPath, typ)
		}
	}
}

func TestModelRuleDetectsValues(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", `package model
type Entity struct{ id int }
func (e *Entity) ID() int { return e.id }
type Value struct{ v int }
type Container struct{ V int }
type unexported struct{ v int }`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if got := modelTypeProblems([]*ast.File{f}); !slices.Equal(got, []string{"Value"}) {
		t.Errorf("modelTypeProblems = %v", got)
	}
}

func TestExternalRuleDetectsViolations(t *testing.T) {
	cases := []struct {
		from string
		imp  string
		want bool
	}{
		{"account/app/internal/usecase", "github.com/jackc/pgx/v5", false},
		{"account/domain/internal/value", "github.com/google/uuid", false},
		{"account/infra/internal/postgres", "github.com/jackc/pgx/v5", true},
		{"account/app/internal/usecase", "errors", true},
		{"platform/database", "github.com/jackc/pgx/v5", true},
	}
	for _, c := range cases {
		from, _ := locate(module + "/internal/" + c.from)
		if got := !isExternal(c.imp) || externalAllowed(from); got != c.want {
			t.Errorf("%s → %s: got %v, want %v", c.from, c.imp, got, c.want)
		}
	}
}

// unwrappedMethods returns exported methods that return an error but do not start with
// defer derrors.Wrap(&err, ...), so a failure would reach the log without its operation.
func unwrappedMethods(file *ast.File) []string {
	var names []string
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || !fn.Name.IsExported() || fn.Type.Results == nil || fn.Body == nil {
			continue
		}
		results := fn.Type.Results.List
		if id, ok := results[len(results)-1].Type.(*ast.Ident); !ok || id.Name != "error" {
			continue
		}
		if !startsWithWrap(fn.Body) {
			names = append(names, fn.Name.Name)
		}
	}
	return names
}

func startsWithWrap(body *ast.BlockStmt) bool {
	if len(body.List) == 0 {
		return false
	}
	def, ok := body.List[0].(*ast.DeferStmt)
	if !ok {
		return false
	}
	sel, ok := def.Call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "derrors" && sel.Sel.Name == "Wrap"
}

// TestFailuresCarryTheirOperation checks that infra adapters and use cases add their operation to errors (ADR-008).
func TestFailuresCarryTheirOperation(t *testing.T) {
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || !((w.layer == "infra" && w.sub != "") || (w.layer == "app" && w.sub == "usecase")) {
			continue
		}
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range unwrappedMethods(f) {
				t.Errorf("%s の %s が defer derrors.Wrap(&err, ...) で始まっていません", path, m)
			}
		}
	}
}

func TestWrapRuleDetectsViolations(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", `package x
func (r *R) Wrapped() (err error) { defer derrors.Wrap(&err, "x.R.Wrapped"); return nil }
func (r *R) Missing() error { return nil }
func (r *R) NoError() int { return 0 }
func (r *R) private() error { return nil }`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if got := unwrappedMethods(f); !slices.Equal(got, []string{"Missing"}) {
		t.Errorf("unwrappedMethods = %v", got)
	}
}

// methodsWithoutContext returns interface methods that return an error but do not take
// context.Context first. Ports may be implemented by remote services, so they must accept cancellation.
// A function they are given is held to the same: a repository runs change in its transaction, which
// only the ctx it hands over carries.
func methodsWithoutContext(file *ast.File) []string {
	var names []string
	ast.Inspect(file, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		it, ok := ts.Type.(*ast.InterfaceType)
		if !ok {
			return false
		}
		for _, m := range it.Methods.List {
			fn, ok := m.Type.(*ast.FuncType)
			if !ok || len(m.Names) == 0 {
				continue
			}
			name := ts.Name.Name + "." + m.Names[0].Name
			if returnsError(fn) && !firstParamIsContext(fn) {
				names = append(names, name)
			}
			for _, param := range fn.Params.List {
				if given, ok := param.Type.(*ast.FuncType); ok && returnsError(given) && !firstParamIsContext(given) {
					names = append(names, name+" の引数の関数")
				}
			}
		}
		return false
	})
	return names
}

func returnsError(fn *ast.FuncType) bool {
	if fn.Results == nil {
		return false
	}
	id, ok := fn.Results.List[len(fn.Results.List)-1].Type.(*ast.Ident)
	return ok && id.Name == "error"
}

func firstParamIsContext(fn *ast.FuncType) bool {
	if fn.Params == nil || len(fn.Params.List) == 0 {
		return false
	}
	sel, ok := fn.Params.List[0].Type.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "context" && sel.Sel.Name == "Context"
}

// TestPortsTakeContext checks the ports (app/internal/port) and repositories (domain/internal/repository).
func TestPortsTakeContext(t *testing.T) {
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || !((w.layer == "app" && w.sub == "port") || (w.layer == "domain" && w.sub == "repository")) {
			continue
		}
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range methodsWithoutContext(f) {
				t.Errorf("%s の %s が context.Context を最初の引数に取っていません", path, m)
			}
		}
	}
}

func TestContextRuleDetectsViolations(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", `package port
type P interface {
	WithCtx(ctx context.Context, s string) error
	Missing(s string) (int, error)
	NoError() time.Duration
	Update(ctx context.Context, change func(context.Context, *T) error) error
	Outside(ctx context.Context, change func(*T) error) error
}`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if got := methodsWithoutContext(f); !slices.Equal(got, []string{"P.Missing", "P.Outside の引数の関数"}) {
		t.Errorf("methodsWithoutContext = %v", got)
	}
}

// outerContextUses returns the lines where a function literal that is handed a ctx uses the one around
// it instead. In a repository's change, that one is outside the transaction: what it reads takes a
// second connection while the first holds a lock, and enough of them at once use up the pool.
func outerContextUses(fset *token.FileSet, file *ast.File) []int {
	var lines []int
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.FuncLit)
		if !ok || !firstParamIsContext(lit.Type) {
			return true
		}
		if names := lit.Type.Params.List[0].Names; len(names) == 1 && names[0].Name == "ctx" {
			return true
		}
		ast.Inspect(lit.Body, func(n ast.Node) bool {
			if inner, ok := n.(*ast.FuncLit); ok && firstParamIsContext(inner.Type) {
				return false // looked at by itself
			}
			if id, ok := n.(*ast.Ident); ok && id.Name == "ctx" {
				lines = append(lines, fset.Position(id.Pos()).Line)
			}
			return true
		})
		return true
	})
	return lines
}

func TestFunctionsUseTheContextTheyAreHanded(t *testing.T) {
	for _, p := range listPackages(t) {
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range outerContextUses(fset, f) {
				t.Errorf("%s:%d は、渡された ctx ではなく外側の ctx を使っています（トランザクションの外で動きます。ADR-023）", path, line)
			}
		}
	}
}

func TestOuterContextRuleDetectsViolations(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", `package usecase
func run(ctx context.Context) {
	update(ctx, func(ctx context.Context, t *T) error { return read(ctx) })
	update(ctx, func(_ context.Context, t *T) error { return t.Change() })
	update(ctx, func(_ context.Context, t *T) error { return read(ctx) })
	update(ctx, func(tx context.Context, t *T) error { return read(ctx) })
	each(func(t *T) error { return read(ctx) })
}`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if got := outerContextUses(fset, f); !slices.Equal(got, []int{5, 6}) {
		t.Errorf("outerContextUses = %v", got)
	}
}

// kmsImplementations holds the KeyService implementations (local, AWS KMS). Only the composition
// root and config choose one; contexts' infra get a kms.Envelope (ADR-021 §5).
const kmsImplementations = module + "/internal/platform/kms/"

func kmsImplementationAllowed(from, to string) bool {
	if !strings.HasPrefix(to, kmsImplementations) || strings.HasPrefix(to, kmsImplementations+"internal/") {
		return true
	}
	return from == module+"/cmd/server" || from == module+"/internal/platform/config"
}

func TestKMSImplementationsOnlyFromComposition(t *testing.T) {
	for _, p := range listPackages(t) {
		for _, imp := range p.Imports {
			if !kmsImplementationAllowed(p.ImportPath, imp) {
				t.Errorf("%s が %s を import しています（KMS の実装を選ぶのは cmd/server だけ。ADR-021 の 5）", p.ImportPath, imp)
			}
		}
	}
}

func TestKMSRuleDetectsViolations(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{"cmd/server", "internal/platform/kms/local", true},
		{"internal/platform/config", "internal/platform/kms/local", true},
		{"internal/session/infra/internal/standardtoken", "internal/platform/kms/local", false},
		{"internal/session/infra/internal/standardtoken", "internal/platform/kms", true},
		{"internal/platform/kms", "internal/platform/kms/internal/aad", true},
	}
	for _, c := range cases {
		if got := kmsImplementationAllowed(module+"/"+c.from, module+"/"+c.to); got != c.want {
			t.Errorf("%s → %s: got %v, want %v", c.from, c.to, got, c.want)
		}
	}
}
