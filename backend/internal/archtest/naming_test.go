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

// Naming rules of ADR-007 ("名前の付け方") that a machine can check:
//   - a port (app/internal/port) is an interface named <role>Port;
//   - a repository (domain/internal/repository) is an interface named <aggregate>Repository;
//   - a field of a use case's ...Deps whose type is a port or a domain type is named after its
//     type, with a role in front only when the struct has two fields of that type;
//   - a use case holds its ...Deps in a field named deps.
//
// namingPending lists the names that have not moved yet, as docs/naming-migration.md plans. Keys
// are those of namingViolations. Entries that no longer apply fail the test, so that the list
// shrinks with each rename.
var namingPending = map[string]string{
	// site
	"deps site.Deps.Audit":       "docs/naming-migration.md の site で移る",
	"deps site.Deps.Pages":       "docs/naming-migration.md の site で移る",
	"deps site.Deps.Sites":       "docs/naming-migration.md の site で移る",
	"deps site.Deps.Tx":          "docs/naming-migration.md の site で移る",
	"holder site.Service.d":      "docs/naming-migration.md の site で移る",
	"port site.AuditLog":         "docs/naming-migration.md の site で移る",
	"port site.PageReader":       "docs/naming-migration.md の site で移る",
	"port site.Transactor":       "docs/naming-migration.md の site で移る",
	"repository site.Repository": "docs/naming-migration.md の site で移る",

	// systemuser
	"deps systemuser.Deps.Audit":       "docs/naming-migration.md の systemuser で移る",
	"deps systemuser.Deps.SystemUsers": "docs/naming-migration.md の systemuser で移る",
	"deps systemuser.Deps.Tx":          "docs/naming-migration.md の systemuser で移る",
	"holder systemuser.Service.d":      "docs/naming-migration.md の systemuser で移る",
	"port systemuser.Accounts":         "docs/naming-migration.md の systemuser で移る",
	"port systemuser.AuditLog":         "docs/naming-migration.md の systemuser で移る",
	"port systemuser.Transactor":       "docs/naming-migration.md の systemuser で移る",
	"repository systemuser.Repository": "docs/naming-migration.md の systemuser で移る",

	// organization
	"deps organization.Deps.Audit":         "docs/naming-migration.md の organization で移る",
	"deps organization.Deps.History":       "docs/naming-migration.md の organization で移る",
	"deps organization.Deps.Members":       "docs/naming-migration.md の organization で移る",
	"deps organization.Deps.Organizations": "docs/naming-migration.md の organization で移る",
	"deps organization.Deps.Tx":            "docs/naming-migration.md の organization で移る",
	"holder organization.Service.d":        "docs/naming-migration.md の organization で移る",
	"port organization.AuditLog":           "docs/naming-migration.md の organization で移る",
	"port organization.Locker":             "docs/naming-migration.md の organization で移る",
	"port organization.MemberReader":       "docs/naming-migration.md の organization で移る",
	"port organization.NameHistory":        "docs/naming-migration.md の organization で移る",
	"port organization.Transactor":         "docs/naming-migration.md の organization で移る",
	"repository organization.Repository":   "docs/naming-migration.md の organization で移る",

	// audit
	"deps audit.Deps.Audit":       "docs/naming-migration.md の audit で移る",
	"deps audit.Deps.Events":      "docs/naming-migration.md の audit で移る",
	"deps audit.Deps.Users":       "docs/naming-migration.md の audit で移る",
	"holder audit.Service.d":      "docs/naming-migration.md の audit で移る",
	"port audit.AuditLog":         "docs/naming-migration.md の audit で移る",
	"port audit.UserDirectory":    "docs/naming-migration.md の audit で移る",
	"repository audit.Repository": "docs/naming-migration.md の audit で移る",

	// account
	"deps account.Deps.Accounts":           "docs/naming-migration.md の account で移る",
	"deps account.Deps.Attempts":           "docs/naming-migration.md の account で移る",
	"deps account.Deps.Audit":              "docs/naming-migration.md の account で移る",
	"deps account.Deps.Codes":              "docs/naming-migration.md の account で移る",
	"deps account.Deps.Hasher":             "docs/naming-migration.md の account で移る",
	"deps account.Deps.Organizations":      "docs/naming-migration.md の account で移る",
	"deps account.Deps.Sessions":           "docs/naming-migration.md の account で移る",
	"deps account.Deps.Tx":                 "docs/naming-migration.md の account で移る",
	"holder account.Service.d":             "docs/naming-migration.md の account で移る",
	"port account.AuditLog":                "docs/naming-migration.md の account で移る",
	"port account.Locker":                  "docs/naming-migration.md の account で移る",
	"port account.Notifier":                "docs/naming-migration.md の account で移る",
	"port account.OrganizationDirectory":   "docs/naming-migration.md の account で移る",
	"port account.PasswordHasher":          "docs/naming-migration.md の account で移る",
	"port account.SessionRevoker":          "docs/naming-migration.md の account で移る",
	"port account.SystemUsers":             "docs/naming-migration.md の account で移る",
	"port account.Transactor":              "docs/naming-migration.md の account で移る",
	"repository account.PasswordTokens":    "docs/naming-migration.md の account で移る",
	"repository account.Repository":        "docs/naming-migration.md の account で移る",
	"repository account.SignInAttempts":    "docs/naming-migration.md の account で移る",
	"repository account.VerificationCodes": "docs/naming-migration.md の account で移る",

	// session
	"deps session.Deps.AccessKeys":            "docs/naming-migration.md の session で移る",
	"deps session.Deps.AccessTokens":          "docs/naming-migration.md の session で移る",
	"deps session.Deps.Applications":          "docs/naming-migration.md の session で移る",
	"deps session.Deps.Audit":                 "docs/naming-migration.md の session で移る",
	"deps session.Deps.Listings":              "docs/naming-migration.md の session で移る",
	"deps session.Deps.RefreshTokens":         "docs/naming-migration.md の session で移る",
	"deps session.Deps.Sessions":              "docs/naming-migration.md の session で移る",
	"deps session.Deps.Subjects":              "docs/naming-migration.md の session で移る",
	"deps session.Deps.SystemUsers":           "docs/naming-migration.md の session で移る",
	"deps session.Deps.TemporaryTokens":       "docs/naming-migration.md の session で移る",
	"deps session.Deps.Tx":                    "docs/naming-migration.md の session で移る",
	"deps session.KeepSigningKeysDeps.Audit":  "docs/naming-migration.md の session で移る",
	"deps session.KeepSigningKeysDeps.Tx":     "docs/naming-migration.md の session で移る",
	"holder session.GetStandardJWKSUsecase.d": "docs/naming-migration.md の session で移る",
	"holder session.KeepSigningKeysUsecase.d": "docs/naming-migration.md の session で移る",
	"holder session.ListSigningKeysUsecase.d": "docs/naming-migration.md の session で移る",
	"holder session.Service.d":                "docs/naming-migration.md の session で移る",
	"port session.AuditLog":                   "docs/naming-migration.md の session で移る",
	"port session.KeySet":                     "docs/naming-migration.md の session で移る",
	"port session.Locker":                     "docs/naming-migration.md の session で移る",
	"port session.SessionListing":             "docs/naming-migration.md の session で移る",
	"port session.SigningKeyPairs":            "docs/naming-migration.md の session で移る",
	"port session.StandardAccessTokens":       "docs/naming-migration.md の session で移る",
	"port session.SubjectReader":              "docs/naming-migration.md の session で移る",
	"port session.SystemUserDirectory":        "docs/naming-migration.md の session で移る",
	"port session.TokenCodec":                 "docs/naming-migration.md の session で移る",
	"port session.Transactor":                 "docs/naming-migration.md の session で移る",
	"repository session.Repository":           "docs/naming-migration.md の session で移る",
}

// namingViolations returns the names in f that break the rules, as "<kind> <context>.<name>".
// layer and sub say where f is (app/port, domain/repository or app/usecase).
func namingViolations(context, layer, sub string, f *ast.File) []string {
	var out []string
	add := func(kind, name string) { out = append(out, fmt.Sprintf("%s %s.%s", kind, context, name)) }
	for _, d := range f.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts := spec.(*ast.TypeSpec)
			switch {
			case layer == "app" && sub == "port":
				if _, ok := ts.Type.(*ast.InterfaceType); ok && !strings.HasSuffix(ts.Name.Name, "Port") {
					add("port", ts.Name.Name)
				}
			case layer == "domain" && sub == "repository":
				// "Repository" alone does not say which aggregate it stores.
				if _, ok := ts.Type.(*ast.InterfaceType); ok && (!strings.HasSuffix(ts.Name.Name, "Repository") || ts.Name.Name == "Repository") {
					add("repository", ts.Name.Name)
				}
			case layer == "app" && sub == "usecase":
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				if strings.HasSuffix(ts.Name.Name, "Deps") {
					for _, field := range misnamedDeps(st) {
						add("deps", ts.Name.Name+"."+field)
					}
					continue
				}
				for _, field := range st.Fields.List {
					id, ok := field.Type.(*ast.Ident)
					if !ok || !strings.HasSuffix(id.Name, "Deps") {
						continue
					}
					for _, n := range field.Names {
						if n.Name != "deps" {
							add("holder", ts.Name.Name+"."+n.Name)
						}
					}
				}
			}
		}
	}
	return out
}

// misnamedDeps returns the fields of a ...Deps struct whose name does not follow their port or
// domain type. Other fields (Now func() time.Time, settings) are not tools and keep their names.
func misnamedDeps(st *ast.StructType) []string {
	typeOf := func(e ast.Expr) (string, bool) {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			return "", false
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || (pkg.Name != "port" && pkg.Name != "domain") {
			return "", false
		}
		return sel.Sel.Name, true
	}
	count := map[string]int{}
	for _, field := range st.Fields.List {
		if name, ok := typeOf(field.Type); ok {
			count[name] += max(len(field.Names), 1)
		}
	}
	var out []string
	for _, field := range st.Fields.List {
		typeName, ok := typeOf(field.Type)
		if !ok {
			continue
		}
		for _, n := range field.Names {
			if n.Name == typeName || (count[typeName] > 1 && strings.HasSuffix(n.Name, typeName)) {
				continue
			}
			out = append(out, n.Name)
		}
	}
	return out
}

func TestNamesFollowTheRules(t *testing.T) {
	found := map[string]bool{}
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) {
			continue
		}
		if !(w.layer == "app" && (w.sub == "port" || w.sub == "usecase")) && !(w.layer == "domain" && w.sub == "repository") {
			continue
		}
		for _, name := range p.GoFiles {
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range namingViolations(w.top, w.layer, w.sub, f) {
				found[v] = true
			}
		}
	}
	var violations, stale []string
	for v := range found {
		if _, pending := namingPending[v]; !pending {
			violations = append(violations, v)
		}
	}
	for v := range namingPending {
		if !found[v] {
			stale = append(stale, v)
		}
	}
	sort.Strings(violations)
	sort.Strings(stale)
	for _, v := range violations {
		t.Errorf("%s は ADR-007 の「名前の付け方」に合っていません（ポートは <役割>Port、リポジトリは <集約>Repository、"+
			"Deps のフィールドは型の名前、Deps を持つフィールドは deps）", v)
	}
	for _, v := range stale {
		t.Errorf("namingPending の %s は、もう当てはまりません（名前を変え終わりました）。消してください", v)
	}
}

func TestNamingRulesDetectViolations(t *testing.T) {
	parse := func(src string) *ast.File {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	ports := parse(`package port
type AuditLogPort interface{ Record() error }
type Notifier interface{ Send() error }
type JWK struct{ Kid string }`)
	if got := namingViolations("c", "app", "port", ports); !slices.Equal(got, []string{"port c.Notifier"}) {
		t.Errorf("ports: %v", got)
	}
	repositories := parse(`package repository
type AccountRepository interface{ Find() error }
type Repository interface{ Find() error }`)
	if got := namingViolations("c", "domain", "repository", repositories); !slices.Equal(got, []string{"repository c.Repository"}) {
		t.Errorf("repositories: %v", got)
	}
	usecases := parse(`package usecase
type XDeps struct {
	AccountRepository     domain.AccountRepository
	Audit                 port.AuditLogPort
	AccessTokenCodecPort  port.TokenCodecPort
	RefreshTokenCodecPort port.TokenCodecPort
	Codec                 port.ClockPort
	Now                   func() time.Time
	AdminEmail            string
}
type XUsecase struct{ deps XDeps }
type Service struct{ d Deps }`)
	want := []string{"deps c.XDeps.Audit", "deps c.XDeps.Codec", "holder c.Service.d"}
	if got := namingViolations("c", "app", "usecase", usecases); !slices.Equal(got, want) {
		t.Errorf("use cases: %v, want %v", got, want)
	}
}
