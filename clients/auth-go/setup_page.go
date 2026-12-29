package teppenauth

import (
	"bytes"
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/go-jose/go-jose/v4"
)

// setupPage is /auth-setup, which shows whether the app is approved, and /auth-setup/jwks.json, from
// which the auth app takes the key when an owner requests the approval.
//
// They need no sign-in: they give only what is public, and no visit changes a key that is requested or
// approved.
type setupPage struct{ app *registeredApp }

func (p setupPage) routes() []Route {
	return []Route{
		{http.MethodGet, "/auth-setup", p.show},
		{http.MethodGet, "/auth-setup/jwks.json", p.publishNextKey},
	}
}

func (p setupPage) publishNextKey(w http.ResponseWriter, r *http.Request) {
	if err := p.app.keys.makeNext(r.Context()); err != nil {
		refuse(w, err)
		return
	}
	key, err := p.app.keys.findNext(r.Context())
	if err != nil {
		refuse(w, err)
		return
	}
	set, err := json.Marshal(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{key.publicJWK()}})
	if err != nil {
		refuse(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/jwk-set+json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(set) // the auth app has gone
}

// setupView is what setupTemplate shows.
type setupView struct {
	AppID, IssuerURL string
	State            string // unanswered, approved, requested or none
	Alerts           []string
	Key, NewKey      string // thumbprints
}

func (v setupView) Reloads() bool { return v.State != "approved" || v.NewKey != "" }

func (p setupPage) show(w http.ResponseWriter, r *http.Request) {
	view, err := p.view(r)
	if err != nil {
		refuse(w, err)
		return
	}
	var page bytes.Buffer
	if err := setupTemplate.Execute(&page, view); err != nil {
		refuse(w, err)
		return
	}
	writePage(w, http.StatusOK, page.Bytes())
}

func (p setupPage) view(r *http.Request) (setupView, error) {
	view := setupView{AppID: p.app.appID, IssuerURL: p.app.oauth2.issuerURL}
	approval, err := p.app.approval(r.Context())
	var unanswered *authAppError
	if errors.As(err, &unanswered) {
		slog.Error("teppen-auth: the auth app did not answer about the approval", "error", err)
		view.State = "unanswered"
		why := "認証アプリにつながりませんでした。AUTH_ISSUER_URL と、このアプリのサーバーから認証アプリにつながるかを確かめてください。"
		if unanswered.refusedWith != "" {
			why = "認証アプリに断られました。AUTH_APP_ID・AUTH_ISSUER_URL と、サーバーの時刻を確かめてください。（" +
				unanswered.refusedWith + ": " + unanswered.cause.Error() + "）"
		}
		view.Alerts = append(view.Alerts, why)
		return view, nil
	}
	if err != nil {
		return setupView{}, err
	}
	if err := p.app.keep(r.Context(), approval); err != nil {
		return setupView{}, err
	}
	switch approval.nextStatus {
	case keyRejected:
		view.Alerts = append(view.Alerts, "管理者が、前の申し込みを断りました。")
	case keyExpired:
		view.Alerts = append(view.Alerts, "前の申し込みは、期限が切れました。")
	}
	var requested string
	if approval.nextStatus == keyRequested {
		if requested, err = approval.keys.next.thumbprint(); err != nil {
			return setupView{}, err
		}
	}
	switch key := approval.usable(); {
	case key != nil:
		view.State, view.NewKey = "approved", requested
		view.Key, err = key.thumbprint()
	case requested != "":
		view.State, view.Key = "requested", requested
	default:
		view.State = "none"
		if approval.keys.approved != nil {
			view.Alerts = append(view.Alerts, "前に承認された鍵は、使えなくなっています。管理者が承認を外したか、別の鍵に入れ替わりました。")
		}
	}
	return view, err
}

var setupTemplate = template.Must(template.New("auth-setup").Parse(`<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
{{if .Reloads}}<meta http-equiv="refresh" content="10">{{end}}
<title>アプリの承認</title><style>
*{box-sizing:border-box;margin:0}
body{font:15px/1.7 system-ui,sans-serif;color:#0f172a;background:#f8fafc}
main{max-width:720px;margin:0 auto;padding:32px 20px;display:grid;gap:16px}
h1{font-size:22px;display:flex;align-items:center;gap:12px}
section{background:#fff;border:1px solid #e2e8f0;border-radius:8px;padding:20px;display:grid;gap:14px}
dl{display:grid;grid-template-columns:auto 1fr;gap:4px 18px;font-size:14px}
dt{color:#64748b}
dd{font-family:ui-monospace,monospace;font-size:13px;word-break:break-all;align-self:center}
.badge{font-size:13px;padding:1px 10px;border-radius:5px;background:#e2e8f0;color:#334155}
.requested{background:#fef3c7;color:#92400e}.approved{background:#d1fae5;color:#065f46}
.hint{color:#64748b;font-size:13px}
.note{background:#fef2f2;color:#991b1b;border-radius:6px;padding:10px 12px;font-size:14px}
.button{display:inline-block;justify-self:start;font:600 14px system-ui,sans-serif;background:#0284c7;color:#fff;border:1px solid #0284c7;border-radius:6px;padding:8px 14px;text-decoration:none}
ol{padding-left:1.4em}
</style></head><body><main>
<h1>アプリの承認 <span class="badge {{.State}}">
{{- if eq .State "approved"}}承認済み{{else if eq .State "requested"}}承認待ち{{else if eq .State "none"}}承認前{{else}}確かめられません{{end -}}
</span></h1>
<dl><dt>アプリの ID</dt><dd>{{.AppID}}</dd><dt>認証アプリ</dt><dd>{{.IssuerURL}}</dd></dl>
<section>
{{range .Alerts}}<p class="note" role="alert">{{.}}</p>{{end}}
{{if eq .State "approved"}}
<p>管理者がこのアプリを承認しました。することはありません。</p>
<dl><dt>鍵の指紋</dt><dd>{{.Key}}</dd></dl>
{{if .NewKey}}<p>新しい鍵への入れ替えを、管理者が決めるのを待っています。承認されるまで、いまの鍵を使います。</p>
<dl><dt>新しい鍵の指紋</dt><dd>{{.NewKey}}</dd></dl>{{end}}
<p class="hint">鍵を入れ替えるときは、認証アプリの画面で「鍵を入れ替える」を押します。</p>
{{else if eq .State "requested"}}
<p>管理者が決めるのを待っています。決まると、この画面は自動で変わります。</p>
<dl><dt>申し込んだ鍵の指紋</dt><dd>{{.Key}}</dd></dl>
{{template "open" .}}
{{else if eq .State "none"}}
<p>このアプリが認証アプリの API を呼ぶには、管理者の承認が要ります。アプリの持ち主が、認証アプリの画面で申し込んでください。</p>
<ol><li>「アプリの URL」に、このアプリの URL を登録する</li><li>「承認」で、リポジトリの URL を入れて申し込む</li></ol>
{{template "open" .}}
<p class="hint">鍵は、申し込むと認証アプリがこのアプリから取ります。作ったり貼ったりする必要はありません。</p>
<p class="hint">認証アプリの画面で承認待ちか承認済みなのに、ここが「承認前」のままなら、このアプリは申し込んだ鍵を持っていません。鍵の置き場を確かめて、申し込み直してください。</p>
{{end}}
</section>
</main></body></html>
{{- define "open"}}<p><a class="button" href="{{.IssuerURL}}/apps/{{.AppID}}" target="_blank" rel="noreferrer">認証アプリの画面を開く</a></p>{{end}}`))
