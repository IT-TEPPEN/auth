package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// Audit log rule of ADR-012: a use case that changes stored data records it in the audit log, so
// that a new operation cannot be added without one. The check sees only whether AuditLogPort.Record
// is called; what is recorded is checked by the integration tests.

// writeMethod names the repository and port methods that change stored data. Called on the
// use case's dependencies (u.deps.<Field>.<Method>), other than the audit log itself.
var writeMethod = regexp.MustCompile(`^(Create|Update|Save|Delete|Record|Remove|Insert|End|Revoke)`)

// auditExempt lists use cases that change stored data without an audit record, with the reason.
// Keys are "<context>.<receiver>.<method>". Entries that no longer apply fail the test, so that
// the list stays true.
var auditExempt = map[string]string{
	// Tokens for users: the sign-in itself is recorded (auth:sign_in). Refreshing extends it.
	"session.tokenIssuer.issueFor":                 "サインインの記録（account の auth:sign_in）に含まれる。リフレッシュは記録しない",
	"session.RevokeAllSessionsInternalUsecase.Run": "account が、止めるきっかけ（users:deactivate・users:delete）を記録する（ADR-013、ADR-027 の 5）",
	"session.EndAllSignInsInternalUsecase.Run":     "account が、止めるきっかけ（users:change_password・users:set_password）を記録する（ADR-027 の 5）",
	// Accounts: the change of the account that stops the sessions is recorded by AccountRepository.
	"account.SetUserActiveUsecase.Run": "セッションの停止は、無効化の記録（users:deactivate）に数を残す",
	"account.DeleteUserUsecase.Run":    "セッションの停止は、削除の記録（users:delete）に数を残す",
	"account.ResetPasswordUsecase.Run": "セッションの停止は、パスワードの設定の記録（users:set_password）に含まれる",
	// Sign-ins (ADR-027): starting and ending one is part of signing in and out.
	"session.tokenIssuer.startSignIn": "サインインの記録（account の auth:sign_in）に含まれる",
	"session.tokenIssuer.useSignIn":   "サインインを延ばすだけ。リフレッシュと同じく記録しない",
	"session.SignOutUsecase.Run":      "サインアウトの記録（auth:sign_out。リフレッシュセッションのリポジトリが書く）に含まれる",
	// Authorization codes (ADR-010 §2): the token endpoint records the tokens a code is traded for.
	"session.StartAuthorizationUsecase.Run":                         "認可コードはトークンに換えたとき（/oauth2/token）に記録する",
	"session.ResumeAuthorizationUsecase.Run":                        "認可コードはトークンに換えたとき（/oauth2/token）に記録する",
	"session.authorizer.currentSignIn":                              "サインインを延ばすだけ。リフレッシュと同じく記録しない",
	"session.DeleteExpiredAuthorizationRequestsInternalUsecase.Run": "期限が切れて誰も使えない行を消すだけ",
	"session.DeleteExpiredAccessTokensInternalUsecase.Run":          "期限が切れたトークンの、出した記録を消すだけ",
	"session.DeleteExpiredTemporaryTokensInternalUsecase.Run":       "期限が切れて誰も使えない行を消すだけ",
	"session.DeleteEndedRefreshTokensInternalUsecase.Run":           "サインインの上限を過ぎて誰も使えない行を消すだけ",
	"session.ExchangeAuthorizationCodeUsecase.startRefreshToken":    "同じ Run の user_tokens:issue に含まれる。失敗すると記録の前に止まり、アプリには何も渡さない",
	"session.RefuseAuthorizationUsecase.Run":                        "アプリに何も渡さずに認可リクエストを閉じるだけ",
}

// recordingPorts call another context's use cases, which record their own changes. The repositories
// that record are found from their code (recordingMethods).
var recordingPorts = map[string]bool{
	"ManagedSystemUsersPort": true, "ManagedGroupsPort": true, "ManagedAppsPort": true,
}

// logWrites write records that are a log themselves, not data the audit log follows, with the reason.
var logWrites = map[string]string{
	"SignInAttemptRepository.Record": "サインインの試行の記録。ロックの判断に使うログで、サインイン自体の監査は AccountRepository が書く",
}

type auditUse struct{ writes, records bool }

// auditUses reports, per function of a use case file, whether it writes and whether it records.
// Closures count toward the function they are in (e.g. the body of WithinTx). A write in recorded
// ("<Repository>.<Method>") writes its audit record itself.
func auditUses(f *ast.File, recorded map[string]bool) map[string]auditUse {
	out := map[string]auditUse{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		name := fn.Name.Name
		if recv := receiverType(fn); recv != "" {
			name = recv + "." + name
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
			case !auditFields[field] && !recordingPorts[field] && !recorded[field+"."+method] &&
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

// recordingMethods returns the "<Repository>.<Method>" of a package's repositories that reach an
// audit.Recorder, directly or through the package's own functions.
func recordingMethods(files []*ast.File) map[string]bool {
	repositories := map[string]string{} // implementing type -> domain interface
	recorders := map[string]bool{}      // "<type>.<field>" of type audit.Recorder
	calls := map[string][]string{}      // function -> the package's functions it calls
	records := map[string]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec: // _ domain.XRepository = (*T)(nil)
				if iface, impl, ok := implementation(n); ok {
					repositories[impl] = iface
				}
			case *ast.TypeSpec:
				st, ok := n.Type.(*ast.StructType)
				if !ok {
					return true
				}
				for _, field := range st.Fields.List {
					if index, ok := field.Type.(*ast.IndexExpr); ok && isSelector(index.X, "audit", "Recorder") {
						for _, name := range field.Names {
							recorders[n.Name.Name+"."+name.Name] = true
						}
					}
				}
			}
			return true
		})
	}
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			name, recv, self := fn.Name.Name, receiverType(fn), ""
			if recv != "" {
				name = recv + "." + name
				if names := fn.Recv.List[0].Names; len(names) == 1 {
					self = names[0].Name
				}
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fun := call.Fun.(type) {
				case *ast.Ident:
					calls[name] = append(calls[name], fun.Name)
				case *ast.SelectorExpr:
					switch x := fun.X.(type) {
					case *ast.Ident: // r.method()
						if x.Name == self {
							calls[name] = append(calls[name], recv+"."+fun.Sel.Name)
						}
					case *ast.SelectorExpr: // r.recorder.Record()
						if fun.Sel.Name == "Record" && isSelector(x, self, x.Sel.Name) && recorders[recv+"."+x.Sel.Name] {
							records[name] = true
						}
					}
				}
				return true
			})
		}
	}
	for changed := true; changed; {
		changed = false
		for name, callees := range calls {
			if !records[name] && slices.ContainsFunc(callees, func(callee string) bool { return records[callee] }) {
				records[name], changed = true, true
			}
		}
	}
	out := map[string]bool{}
	for name := range records {
		if impl, method, ok := strings.Cut(name, "."); ok && repositories[impl] != "" && ast.IsExported(method) {
			out[repositories[impl]+"."+method] = true
		}
	}
	return out
}

func implementation(spec *ast.ValueSpec) (iface, impl string, ok bool) {
	sel, isSel := spec.Type.(*ast.SelectorExpr)
	if !isSel || len(spec.Values) != 1 {
		return "", "", false
	}
	call, isCall := spec.Values[0].(*ast.CallExpr)
	if !isCall {
		return "", "", false
	}
	paren, isParen := call.Fun.(*ast.ParenExpr)
	if !isParen {
		return "", "", false
	}
	star, isStar := paren.X.(*ast.StarExpr)
	if !isStar {
		return "", "", false
	}
	id, isIdent := star.X.(*ast.Ident)
	if !isIdent || !isSelector(sel, "domain", sel.Sel.Name) {
		return "", "", false
	}
	return sel.Sel.Name, id.Name, true
}

func isSelector(e ast.Expr, x, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == x
}

func receiverType(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return ""
	}
	recv := fn.Recv.List[0].Type
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = star.X
	}
	id, ok := recv.(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name
}

// auditFields name the audit log among the dependencies.
var auditFields = map[string]bool{"AuditLogPort": true}

// dependencyCall matches <x>.deps.<field>.<method>(...), a call on the use case's dependencies.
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
	if !ok || (deps.Sel.Name != "deps") {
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
	pkgs := listPackages(t)
	recorded := map[string]map[string]bool{} // by context
	for _, p := range pkgs {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || w.layer != "infra" {
			continue
		}
		if recorded[w.top] == nil {
			recorded[w.top] = map[string]bool{}
		}
		var files []*ast.File
		for _, name := range p.GoFiles {
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		for method := range recordingMethods(files) {
			recorded[w.top][method] = true
		}
	}
	uses := map[string]auditUse{}
	for _, p := range pkgs {
		w, ok := locate(p.ImportPath)
		if !ok || !isContext(w.top) || w.layer != "app" {
			continue
		}
		for _, name := range p.GoFiles {
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for fn, u := range auditUses(f, recorded[w.top]) {
				uses[w.top+"."+fn] = u
			}
		}
	}
	if len(uses) == 0 {
		t.Fatal("no use case found; is the package layout changed?")
	}
	unrecorded, stale := auditViolations(uses, auditExempt)
	for _, name := range unrecorded {
		t.Errorf("%s がデータを書き換えていますが、監査ログを書いていません。"+
			"リポジトリの audit.Recorder か AuditLogPort.Record で記録するか、記録しない理由を auditExempt に書いてください（ADR-012）", name)
	}
	for _, name := range stale {
		t.Errorf("auditExempt の %s は、もう当てはまりません（データを書き換えないか、記録しています）。消してください", name)
	}
}

func TestAuditRuleDetectsViolations(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", `package app
func (u *RecordedUsecase) Run(ctx context.Context) error {
	if err := u.deps.WidgetRepository.Delete(ctx, id); err != nil {
		return err
	}
	return u.deps.AuditLogPort.Record(ctx, e)
}
func (u *ForgottenUsecase) Run(ctx context.Context) error { return u.deps.WidgetRepository.Delete(ctx, id) }
func (u *ExemptedUsecase) Run(ctx context.Context) error  { return u.deps.WidgetRepository.Create(ctx, x) }
func (u *ReadOnlyUsecase) Run(ctx context.Context) error  { _, err := u.deps.WidgetRepository.Find(ctx, id); return err }
func (u *RepositoryRecordsUsecase) Run(ctx context.Context) error { return u.deps.WidgetRepository.Update(ctx, id, change) }
func helper(u *ForgottenUsecase) error                    { return u.deps.WidgetRepository.Save(ctx, h) }
`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	exempt := map[string]string{"ExemptedUsecase.Run": "x", "ReadOnlyUsecase.Run": "x", "RecordedUsecase.Run": "x"}
	unrecorded, stale := auditViolations(auditUses(f, map[string]bool{"WidgetRepository.Update": true}), exempt)
	if want := []string{"ForgottenUsecase.Run", "helper"}; !slices.Equal(unrecorded, want) {
		t.Errorf("unrecorded = %v, want %v", unrecorded, want)
	}
	if want := []string{"ReadOnlyUsecase.Run", "RecordedUsecase.Run"}; !slices.Equal(stale, want) {
		t.Errorf("stale = %v, want %v", stale, want)
	}
}

func TestRecordingMethodsFollowTheRecorder(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", `package postgres
var _ domain.WidgetRepository = (*PostgresWidgetRepository)(nil)
type PostgresWidgetRepository struct { recorder audit.Recorder[domain.Event]; other thing }
type unlisted struct { recorder audit.Recorder[domain.Event] }
func (r *PostgresWidgetRepository) Create(ctx context.Context) error { return r.recorder.Record(ctx, e) }
func (r *PostgresWidgetRepository) Update(ctx context.Context) error {
	return r.db.WithinTx(ctx, func(ctx context.Context) error { return r.write(ctx) })
}
func (r *PostgresWidgetRepository) write(ctx context.Context) error { return r.recorder.Record(ctx, e) }
func (r *PostgresWidgetRepository) Delete(ctx context.Context) error { return r.other.Record(ctx, e) }
func (r *PostgresWidgetRepository) DeleteAll(ctx context.Context) error { return nil }
func (u *unlisted) Create(ctx context.Context) error { return u.recorder.Record(ctx, e) }
`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for method := range recordingMethods([]*ast.File{f}) {
		got = append(got, method)
	}
	sort.Strings(got)
	if want := []string{"WidgetRepository.Create", "WidgetRepository.Update"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
