// Package teppenauth signs people in to an app with the IT-TEPPEN auth app, and serves the app's API to
// other apps, as clients/contract/README.md says.
package teppenauth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

const signInLasts = 10 * time.Minute // the auth app keeps the request as long

// SignIn lets people sign in to this app with the auth app.
type SignIn struct {
	settings      Settings
	origin        string
	isHTTPS       bool
	sessionCookie string
	authApp       *authApp
	sessions      *appSessions
	otherAPIs     []OtherAPI
	apiTokens     *apiTokens
}

// NewSignIn: otherAPIs are those the app calls as the person who is signed in (APIToken).
func NewSignIn(settings Settings, store SessionStore, otherAPIs ...OtherAPI) (*SignIn, error) {
	origin, err := originOf(settings.AppURL)
	if err != nil {
		return nil, err
	}
	s := &SignIn{
		settings:      settings,
		origin:        origin,
		isHTTPS:       strings.HasPrefix(origin, "https://"),
		sessionCookie: "teppen_auth_" + settings.AppID,
		authApp:       newAuthApp(settings, otherAPIs),
		otherAPIs:     otherAPIs,
	}
	if s.isHTTPS {
		s.sessionCookie = "__Host-" + s.sessionCookie // no other host of the domain can set it
	}
	s.sessions = &appSessions{store: store, authApp: s.authApp}
	s.apiTokens = newAPITokens(s.authApp)
	return s, nil
}

// Route is what the app serves right under its URL.
type Route struct {
	Method, Path string
	Handler      http.HandlerFunc
}

func (s *SignIn) Routes() []Route {
	return []Route{
		{http.MethodGet, "/auth/sign-in", s.start},
		{http.MethodGet, "/auth/callback", s.comeBack},
		{http.MethodGet, "/auth/me", s.me},
		{http.MethodPost, "/auth/sign-out", s.signOut},
	}
}

func (s *SignIn) AddRoutes(mux *http.ServeMux) {
	for _, route := range s.Routes() {
		mux.Handle(route.Method+" "+route.Path, route.Handler)
	}
}

type userKey struct{}

// Require lets in the people who are signed in to this app, and sends who opens a page to sign in.
func (s *SignIn) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// An app that asks everybody to sign in still has to let them.
		if slices.ContainsFunc(s.Routes(), func(route Route) bool { return route.Path == r.URL.Path }) {
			next.ServeHTTP(w, r)
			return
		}
		current, err := s.session(r, "")
		if err != nil {
			s.Refuse(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, current.User)))
	})
}

// UserFrom returns who makes a request that Require let in. It panics for any other request.
func UserFrom(ctx context.Context) User {
	user, ok := ctx.Value(userKey{}).(User)
	if !ok {
		panic("UserFrom は、Require を付けた処理の中で使ってください")
	}
	return user
}

// APIToken returns the token to call api with, as the person who makes the request. Refuse answers its
// error.
func (s *SignIn) APIToken(r *http.Request, api OtherAPI) (string, error) {
	isKnown := func(known OtherAPI) bool { return known.Identifier == api.Identifier }
	if !slices.ContainsFunc(s.otherAPIs, isKnown) {
		return "", fmt.Errorf("%s は、サインインのときに頼む API に入っていません", api.Identifier)
	}
	current, err := s.session(r, "")
	if err != nil {
		return "", err
	}
	token, err := s.apiTokens.get(r.Context(), current.AccessToken, api.Identifier)
	if refusedWith(err, "invalid_request") {
		// The access token is no longer taken: the sign-in may be over.
		if current, err = s.session(r, current.AccessToken); err != nil {
			return "", err
		}
		token, err = s.apiTokens.get(r.Context(), current.AccessToken, api.Identifier)
	}
	if err != nil {
		slog.Error("teppen-auth: no token for the API of another app", "api", api.Identifier, "error", err)
		if refusedWith(err, "invalid_target") {
			return "", &Refusal{http.StatusForbidden, "このアプリは、あなたの代わりにほかのアプリを使うことを許されていません。", ""}
		}
		return "", &Refusal{http.StatusServiceUnavailable, "認証アプリから、ほかのアプリを使うためのトークンを取れません。", ""}
	}
	return token, nil
}

// Refuse answers a request that may not go on. Who opens a page without being signed in is sent to sign in.
func (s *SignIn) Refuse(w http.ResponseWriter, r *http.Request, err error) {
	var refusal *Refusal
	if errors.As(err, &refusal) && refusal.Status == http.StatusUnauthorized &&
		r.Method == http.MethodGet && showsAPage(r) {
		redirect(w, r, s.signInURL(r.RequestURI)) // not r.URL, which http.StripPrefix changes
		return
	}
	refuse(w, err)
}

func (s *SignIn) session(r *http.Request, refusedToken string) (session, error) {
	notSignedIn := &Refusal{http.StatusUnauthorized, "サインインしていません。", ""}
	id := cookieValue(r, s.sessionCookie)
	if id == "" {
		return session{}, notSignedIn
	}
	if !slices.Contains([]string{http.MethodGet, http.MethodHead, http.MethodOptions}, r.Method) {
		if err := s.refuseOtherPages(r); err != nil {
			return session{}, err
		}
	}
	current, err := s.sessions.find(r.Context(), id, refusedToken)
	var unknown *authAppError
	switch {
	case errors.Is(err, errNotSignedIn):
		return session{}, notSignedIn
	case errors.As(err, &unknown):
		slog.Error("teppen-auth: cannot tell whether a person is still signed in", "error", err)
		return session{}, &Refusal{http.StatusServiceUnavailable, "認証アプリに、サインインを確かめられません。", ""}
	}
	return current, err
}

// refuseOtherPages: the browser sends the cookie also with what a page of another app on the domain makes
// it send.
func (s *SignIn) refuseOtherPages(r *http.Request) error {
	if r.Header.Get("Origin") != s.origin {
		return &Refusal{http.StatusForbidden, "このアプリの画面からの呼び出しではありません。", ""}
	}
	return nil
}

func (s *SignIn) start(w http.ResponseWriter, r *http.Request) {
	asked := signInRequest{
		State: random(32), Nonce: random(32), CodeVerifier: random(48),
		AskedFor: s.authApp.asksFor(), ReturnTo: pathOfApp(r.FormValue("return_to")),
	}
	s.setCookie(w, s.requestCookie(asked.State), encode(asked), signInLasts)
	redirect(w, r, s.authApp.authorizationURL(asked))
}

func (s *SignIn) comeBack(w http.ResponseWriter, r *http.Request) {
	state := r.FormValue("state")
	cookie := s.requestCookie(state)
	asked, ok := decode(cookieValue(r, cookie))
	if !ok || asked.State != state {
		s.failed(w, "サインインの途中の情報がありません。時間がたったか、別のブラウザで開いています。", "/")
		return
	}
	asked.ReturnTo = pathOfApp(asked.ReturnTo)
	s.setCookie(w, cookie, "", 0)
	if refusal := r.FormValue("error"); refusal != "" {
		if refusal == "access_denied" {
			s.failed(w, "このアプリへのサインインが許可されませんでした。", asked.ReturnTo)
			return
		}
		slog.Warn("teppen-auth: the auth app did not sign the person in", "error", refusal)
		s.failed(w, "認証アプリでサインインできませんでした。", asked.ReturnTo)
		return
	}
	id, err := s.finish(r.Context(), asked, r.FormValue("code"))
	var unknown *authAppError
	switch {
	case refusedWith(err, "invalid_grant"):
		s.failed(w, "認証アプリが、サインインを受け付けませんでした。", asked.ReturnTo)
		return
	case errors.As(err, &unknown):
		slog.Error("teppen-auth: a person cannot be signed in", "error", err)
		s.failed(w, "認証アプリにつながらないか、答えを確かめられませんでした。", asked.ReturnTo)
		return
	case err != nil:
		refuse(w, err)
		return
	}
	if before := cookieValue(r, s.sessionCookie); before != "" {
		if err := s.sessions.end(r.Context(), before); err != nil {
			refuse(w, err)
			return
		}
	}
	s.setCookie(w, s.sessionCookie, id, sessionLasts)
	redirect(w, r, s.origin+asked.ReturnTo)
}

func (s *SignIn) finish(ctx context.Context, asked signInRequest, code string) (sessionID string, err error) {
	userID, t, err := s.authApp.exchange(ctx, asked, code)
	if err != nil {
		return "", err
	}
	return s.sessions.start(ctx, userID, t, asked.AskedFor)
}

func (s *SignIn) me(w http.ResponseWriter, r *http.Request) {
	current, err := s.session(r, "")
	if err != nil {
		refuse(w, err)
		return
	}
	writeJSON(w, http.StatusOK, current.User)
}

// signOut ends the session, and tells where the page goes to sign out of the auth app too: else the next
// visit would sign the person in again.
func (s *SignIn) signOut(w http.ResponseWriter, r *http.Request) {
	if err := s.refuseOtherPages(r); err != nil {
		refuse(w, err)
		return
	}
	nextURL := s.settings.AppURL + "/"
	if id := cookieValue(r, s.sessionCookie); id != "" {
		idToken, err := s.sessions.findIDToken(r.Context(), id)
		if err == nil {
			err = s.sessions.end(r.Context(), id)
		}
		if err != nil {
			refuse(w, err)
			return
		}
		if idToken != "" {
			nextURL = s.authApp.signOutURL(idToken, nextURL)
		}
	}
	s.setCookie(w, s.sessionCookie, "", 0)
	if showsAPage(r) {
		redirect(w, r, nextURL)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"next_url": nextURL})
}

func (s *SignIn) signInURL(returnTo string) string {
	return s.settings.AppURL + "/auth/sign-in?" + url.Values{"return_to": {returnTo}}.Encode()
}

// requestCookie is one for each sign-in under way, such as those of two tabs.
func (s *SignIn) requestCookie(state string) string {
	return s.sessionCookie + "_" + state[:min(16, len(state))]
}

// setCookie: a cookie that lasts 0 is deleted.
func (s *SignIn) setCookie(w http.ResponseWriter, name, value string, lasts time.Duration) {
	maxAge := int(lasts.Seconds())
	if maxAge == 0 {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, MaxAge: maxAge, Path: "/",
		HttpOnly: true, Secure: s.isHTTPS, SameSite: http.SameSiteLaxMode,
	})
}

func (s *SignIn) failed(w http.ResponseWriter, why, returnTo string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
	w.WriteHeader(http.StatusBadRequest)
	_, _ = fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>サインインできませんでした</title>
<style>body{font:15px/1.7 system-ui,sans-serif;color:#0f172a;max-width:560px;margin:0 auto;padding:48px 20px}</style>
</head><body><h1>サインインできませんでした</h1><p>%s</p>
<p><a href="%s">もう一度サインインする</a></p></body></html>`, why, html.EscapeString(s.signInURL(returnTo)))
}

// showsAPage: the browser shows the answer itself, of a link or a form, not of a call of a script.
func showsAPage(r *http.Request) bool {
	// Not Sec-Fetch-Mode: browsers leave it out for apps on http.
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

func redirect(w http.ResponseWriter, r *http.Request, to string) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// Browsers read \ as /, and drop control characters.
var pathPattern = regexp.MustCompile(`^/([^/\\\x00-\x20\x7f][^\\\x00-\x20\x7f]*)?$`)

// pathOfApp is returnTo if it is a path of this app, or else its top: a link may not lead to another site.
func pathOfApp(returnTo string) string {
	if len(returnTo) <= 1500 && pathPattern.MatchString(returnTo) {
		return returnTo
	}
	return "/"
}

func cookieValue(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func encode(asked signInRequest) string {
	text, err := json.Marshal(asked)
	if err != nil {
		panic(err) // it has only texts
	}
	return base64.RawURLEncoding.EncodeToString(text)
}

func decode(value string) (signInRequest, bool) {
	var asked signInRequest
	text, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || json.Unmarshal(text, &asked) != nil || asked.State == "" {
		return signInRequest{}, false
	}
	return asked, true
}
