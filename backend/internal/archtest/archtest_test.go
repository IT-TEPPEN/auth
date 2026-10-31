// Package archtest は、ADR-007 の依存のルールを確かめる。違反すると go test（CI）が落ちる。
package archtest

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/IT-TEPPEN/auth"

// コンテキストではない、internal 直下のパッケージ
var nonContexts = map[string]bool{"platform": true, "legacy": true, "archtest": true}

// コンテキストの中の層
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

// where は、パッケージの場所（コンテキストと層）。
type where struct {
	top   string // internal の直下（コンテキスト名、platform など）。cmd などは空
	layer string // コンテキストの中の層（domain・app・infra・httpapi）
	sub   string // domain/internal の下のパッケージ名（value・model など）。domain 直下（公開の入り口）は空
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
	if len(parts) > 3 && w.layer == "domain" && parts[2] == "internal" {
		w.sub = parts[3]
	}
	return w, true
}

func isContext(top string) bool { return top != "" && !nonContexts[top] }

// allowed は、from が to を import してよいか（どちらもこのモジュールの internal のパッケージ）。
func allowed(from, to where, toPath string) bool {
	switch {
	case from.top == "platform":
		return to.top == "platform"
	case from.top == "legacy":
		return to.top == "platform" || (isContext(to.top) && to.layer == "infra")
	case from.top == "archtest":
		return false
	}
	same := to.top == from.top
	// domain の外からは、domain の公開の入り口（domain 直下）だけを使う
	if from.layer != "domain" && to.layer == "domain" && to.sub != "" {
		return false
	}
	switch from.layer {
	case "domain":
		return same && to.layer == "domain" && allowedInDomain(from.sub, to.sub)
	case "app":
		return (same && (to.layer == "domain" || to.layer == "app")) ||
			toPath == module+"/internal/platform/secret"
	case "infra":
		return (same && to.layer != "httpapi") || to.top == "platform"
	case "httpapi":
		return (same && (to.layer == "app" || to.layer == "domain" || to.layer == "httpapi")) || to.top == "platform"
	}
	return false
}

// allowedInDomain は、domain の中の依存の向き。
//
//	value ← model ← それ以外（policy・notification・repository・claims など） ← domain 直下（公開の入り口）
func allowedInDomain(from, to string) bool {
	switch {
	case from == "":
		return to != "" // 入り口は、中のパッケージを公開する
	case to == "":
		return false // 中のパッケージは、入り口を import しない
	case from == "value":
		return false
	case from == "model":
		return to == "value"
	default:
		return to == "value" || to == "model"
	}
}

func TestDependencyRules(t *testing.T) {
	for _, p := range listPackages(t) {
		from, ok := locate(p.ImportPath)
		if !ok {
			continue // cmd/server は組み立てなので、何を import してもよい
		}
		if isContext(from.top) && !layers[from.layer] {
			t.Errorf("%s: コンテキストの中は domain・app・infra・httpapi のどれかに置いてください", p.ImportPath)
			continue
		}
		for _, imp := range p.Imports {
			if from.layer == "domain" && !strings.HasPrefix(imp, module) && strings.Contains(strings.Split(imp, "/")[0], ".") {
				t.Errorf("%s が外部のライブラリ %s を import しています（domain は標準ライブラリだけ）", p.ImportPath, imp)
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

// TestRestoreOnlyFromInfra は、保存済みの値から作り直す関数（Restore...、値を確かめない）を、
// 同じコンテキストの infra（と domain の中）だけが呼んでいることを確かめる。
func TestRestoreOnlyFromInfra(t *testing.T) {
	for _, p := range listPackages(t) {
		from, _ := locate(p.ImportPath)
		for _, name := range p.GoFiles {
			path := filepath.Join(p.Dir, name)
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			// このファイルで、どの名前がどのコンテキストの domain を指すか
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

// TestRulesDetectViolations は、ルールそのものが違反を見逃さないことを確かめる。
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
		{"account/domain", "account/app", false},
		{"account/infra", "account/app", true},
		{"account/httpapi", "account/infra", false},
		{"account/app", "session/app", false},
		{"session/infra", "account/domain", false},
		{"account/app", "platform/secret", true},
		{"account/app", "platform/database", false},
		{"platform/mail", "account/domain", false},
		{"legacy", "account/infra", true},
		{"legacy", "account/app", false},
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
