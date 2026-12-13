package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"testing"
)

// Audit log rule of ADR-012: a use case that changes stored data records it in the audit log, so
// that a new operation cannot be added without one. The check sees only whether Audit.Record is
// called; what is recorded is checked by the integration tests.

// writeMethod names the repository and port methods that change stored data. Called on the
// service's dependencies (s.d.<Field>.<Method>), other than the audit log itself.
var writeMethod = regexp.MustCompile(`^(Create|Update|Save|Delete|Record|Remove|Insert)`)

// auditExempt lists use cases that change stored data without an audit record, with the reason.
// Keys are "<context>.<receiver>.<method>". Entries that no longer apply fail the test, so that
// the list stays true.
var auditExempt = map[string]string{
	// Not operations by anyone: they keep the data consistent and are left out of the audit log.
	"account.Service.EnsureAdmin": "起動時に管理者を用意する処理（APP_ADMIN_EMAIL）。人の操作ではない",

	// Tokens for users: the sign-in itself is recorded (auth:sign_in). Refreshing extends it.
	"session.tokenIssuer.issueFor":           "サインインの記録（account の auth:sign_in）に含まれる。リフレッシュは記録しない",
	"session.IssueTemporaryTokenUsecase.Run": "1.3.0 で記録する（システムユーザーのトークンの発行。ADR-010）",
	"session.RevokeAllSessionsUsecase.Run":   "ユーザーを無効にしたときの記録（account の users:deactivate）に、取り消した数を残す（ADR-013）",
}

// recordingDependencies write the audit record of a change themselves, in the same transaction.
// Repositories turn the aggregate's events into audit events (an event without one fails the write);
// ports call another context's use cases, which record their own. Keys are a field (every write
// method) or "<field>.<method>".
var recordingDependencies = map[string]bool{
	"SystemUserRepository": true, "SiteRepository": true, "OrganizationRepository": true,
	"RefreshSessionRepository.Delete": true, "RefreshSessionRepository.DeleteByKey": true,
	"SigningKeyRepository.Update": true, "AccountRepository.Update": true, "AccountRepository.Create": true,
	"ManagedSystemUsersPort": true,
}

// logWrites write records that are a log themselves, not data the audit log follows, with the reason.
var logWrites = map[string]string{
	"SignInAttemptRepository.Record": "サインインの試行の記録。ロックの判断に使うログで、サインイン自体の監査は AccountRepository が書く",
}

type auditUse struct{ writes, records bool }

// auditUses reports, per function of a use case file, whether it writes and whether it records.
// Closures count toward the function they are in (e.g. the body of WithinTx).
func auditUses(f *ast.File) map[string]auditUse {
	out := map[string]auditUse{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		name := fn.Name.Name
		if fn.Recv != nil && len(fn.Recv.List) == 1 {
			recv := fn.Recv.List[0].Type
			if star, ok := recv.(*ast.StarExpr); ok {
				recv = star.X
			}
			if id, ok := recv.(*ast.Ident); ok {
				name = id.Name + "." + name
			}
		}
		var u auditUse
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			field, method, ok := dependencyCall(call)
			switch {
			case !ok:
			case auditFields[field] && method == "Record":
				u.records = true
			case !auditFields[field] && !recordingDependencies[field] && !recordingDependencies[field+"."+method] &&
				logWrites[field+"."+method] == "" && writeMethod.MatchString(method):
				u.writes = true
			}
			return true
		})
		if u.writes || u.records {
			out[name] = u
		}
	}
	return out
}

// auditFields name the audit log among the dependencies. Audit and d are the names before ADR-007's
// naming rules; they go when docs/naming-migration.md is done.
var auditFields = map[string]bool{"Audit": true, "AuditLogPort": true}

// dependencyCall matches <x>.deps.<field>.<method>(...) (or <x>.d.…), a call on the use case's
// dependencies.
func dependencyCall(call *ast.CallExpr) (field, method string, ok bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", "", false
	}
	dep, ok := sel.X.(*ast.SelectorExpr)
	if !ok {
		return "", "", false
	}
	deps, ok := dep.X.(*ast.SelectorExpr)
	if !ok || (deps.Sel.Name != "deps" && deps.Sel.Name != "d") {
		return "", "", false
	}
	if _, ok := deps.X.(*ast.Ident); !ok {
		return "", "", false
	}
	return dep.Sel.Name, sel.Sel.Name, true
}

// auditViolations returns the writes without a record or an exemption, and the exemptions that no
// longer apply.
func auditViolations(uses map[string]auditUse, exempt map[string]string) (unrecorded, stale []string) {
	for name, u := range uses {
		_, exempted := exempt[name]
		if u.writes && !u.records && !exempted {
			unrecorded = append(unrecorded, name)
		}
	}
	for name := range exempt {
		if u, ok := uses[name]; !ok || !u.writes || u.records {
			stale = append(stale, name)
		}
	}
	sort.Strings(unrecorded)
	sort.Strings(stale)
	return unrecorded, stale
}

func TestUseCasesRecordWrites(t *testing.T) {
	uses := map[string]auditUse{}
	for _, p := range listPackages(t) {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || w.layer != "app" || w.sub != "usecase" {
			continue
		}
		for _, name := range p.GoFiles {
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for fn, u := range auditUses(f) {
				uses[w.top+"."+fn] = u
			}
		}
	}
	if len(uses) == 0 {
		t.Fatal("no use case found; is the package layout changed?")
	}
	unrecorded, stale := auditViolations(uses, auditExempt)
	for _, name := range unrecorded {
		t.Errorf("%s がデータを書き換えていますが、監査ログ（Audit.Record）を書いていません。"+
			"記録するか、記録しない理由を auditExempt に書いてください（ADR-012）", name)
	}
	for _, name := range stale {
		t.Errorf("auditExempt の %s は、もう当てはまりません（データを書き換えないか、記録しています）。消してください", name)
	}
}

func TestAuditRuleDetectsViolations(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", `package usecase
func (s *Service) Recorded(ctx context.Context) error {
	return s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.d.Accounts.Update(ctx, a); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, e)
	})
}
func (s *Service) Forgotten(ctx context.Context) error { return s.d.Sites.Delete(ctx, id) }
func (s *Service) Exempted(ctx context.Context) error  { return s.d.Sites.Create(ctx, x) }
func (s *Service) ReadOnly(ctx context.Context) error  { _, err := s.d.Sites.Find(ctx, id); return err }
func helper(s *Service) error                           { return s.d.Organizations.Save(ctx, h) }
func (u *XUsecase) Run(ctx context.Context) error {
	if err := u.deps.WidgetRepository.Delete(ctx, id); err != nil {
		return err
	}
	return u.deps.AuditLogPort.Record(ctx, e)
}
func (u *YUsecase) Run(ctx context.Context) error { return u.deps.WidgetRepository.Create(ctx, x) }
`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	exempt := map[string]string{"Service.Exempted": "x", "Service.ReadOnly": "x", "Service.Recorded": "x"}
	unrecorded, stale := auditViolations(auditUses(f), exempt)
	if want := []string{"Service.Forgotten", "YUsecase.Run", "helper"}; !slices.Equal(unrecorded, want) {
		t.Errorf("unrecorded = %v, want %v", unrecorded, want)
	}
	if want := []string{"Service.ReadOnly", "Service.Recorded"}; !slices.Equal(stale, want) {
		t.Errorf("stale = %v, want %v", stale, want)
	}
}
