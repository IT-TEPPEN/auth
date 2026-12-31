package httpx

import (
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

// The current API (/api and /api/v2, outside V3Prefix; ADR-018 §2) answers around its endpoints as
// FastAPI on Starlette 0.41 does, and clients rely on it: CORS, the API documents, 404 and 405
// responses, the redirect for a trailing slash, reading the request body, and the 500 response.
// This file keeps those answers.

// fastapi/ holds what the current API serves at /openapi.json, /docs, /redoc and
// /docs/oauth2-redirect, byte for byte. openapi.json is also the list of routes used below.
//
//go:embed fastapi
var fastapiFiles embed.FS

func mustRead(name string) []byte {
	b, err := fastapiFiles.ReadFile("fastapi/" + name)
	if err != nil {
		panic(err)
	}
	return b
}

var openAPIDocument = mustRead("openapi.json")

// route is a path of openapi.json and its methods, in the order they were registered.
type route struct {
	segments []string // "" for a path parameter
	methods  []string
	bodies   map[string]bool // methods that read a JSON body
}

// documentedRoutes are the document routes first (they also answer HEAD), then the paths of
// openapi.json, in the order the 405 answer depends on.
var documentedRoutes = loadRoutes()

func loadRoutes() []route {
	var doc struct {
		Paths orderedPaths `json:"paths"`
	}
	if err := json.Unmarshal(openAPIDocument, &doc); err != nil {
		panic(err)
	}
	routes := []route{}
	for _, p := range []string{"/openapi.json", "/docs", "/docs/oauth2-redirect", "/redoc"} {
		routes = append(routes, route{segments: splitPath(p), methods: []string{"GET", "HEAD"}})
	}
	for _, p := range doc.Paths {
		routes = append(routes, route{segments: splitPath(p.path), methods: p.methods, bodies: p.bodies})
	}
	return routes
}

// orderedPaths reads the paths object of openapi.json keeping the order of paths and methods.
type orderedPaths []struct {
	path    string
	methods []string
	bodies  map[string]bool
}

func (o *orderedPaths) UnmarshalJSON(b []byte) error {
	obj, err := decodePyJSONBytes(b)
	if err != nil {
		return err
	}
	paths, _ := obj.(*pyObject)
	if paths == nil {
		return nil
	}
	for _, p := range paths.keys {
		ops, _ := paths.values[p].(*pyObject)
		if ops == nil {
			continue
		}
		entry := struct {
			path    string
			methods []string
			bodies  map[string]bool
		}{path: p, bodies: map[string]bool{}}
		for _, m := range ops.keys {
			method := strings.ToUpper(m)
			entry.methods = append(entry.methods, method)
			if op, _ := ops.values[m].(*pyObject); op != nil {
				if _, ok := op.get("requestBody"); ok {
					entry.bodies[method] = true
				}
			}
		}
		*o = append(*o, entry)
	}
	return nil
}

// splitPath gives the segments of a path; "/" has none.
func splitPath(p string) []string {
	if p == "/" {
		return []string{}
	}
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for i, s := range parts {
		if strings.HasPrefix(s, "{") || strings.HasPrefix(s, ":") {
			parts[i] = ""
		}
	}
	return parts
}

// matches is Starlette's path match: a parameter is one non-empty segment.
func (r route) matches(path string) bool {
	parts := []string{}
	if path != "/" {
		parts = strings.Split(strings.TrimPrefix(path, "/"), "/")
	}
	if len(parts) != len(r.segments) {
		return false
	}
	for i, s := range r.segments {
		if (s == "" && parts[i] == "") || (s != "" && s != parts[i]) {
			return false
		}
	}
	return true
}

// firstRoute is the route Starlette picks for a path when no route takes the method:
// the first one registered.
func firstRoute(path string) (route, bool) {
	for _, r := range documentedRoutes {
		if r.matches(path) {
			return r, true
		}
	}
	return route{}, false
}

// readsBody reports whether the route (gin's full path) takes a JSON body in openapi.json.
func readsBody(method, fullPath string) bool {
	if fullPath == "" {
		return false
	}
	segments := splitPath(fullPath)
	for _, r := range documentedRoutes {
		if slices.Equal(r.segments, segments) && r.bodies[method] {
			return true
		}
	}
	return false
}

// noCORSHeader marks a response written as Starlette's ServerErrorMiddleware does: it sits outside
// the CORS middleware, so a 500 carries no CORS headers. compatWriter removes the header.
const noCORSHeader = "X-Httpx-No-Cors"

// writeServerError is Starlette's 500: plain text and no CORS headers. Under /api/v3 it is a
// problem (ADR-018).
func writeServerError(c *gin.Context) {
	if isV3(c) {
		writeV3ServerError(c)
		return
	}
	c.Header(noCORSHeader, "1")
	c.Data(http.StatusInternalServerError, "text/plain; charset=utf-8", []byte("Internal Server Error"))
	c.Abort()
}

func recoverPanic(c *gin.Context, err any) {
	slog.ErrorContext(c, "panic", slog.String("method", c.Request.Method), slog.String("route", c.FullPath()), slog.Any("error", err))
	writeServerError(c)
}

// app wraps the gin engine with what Starlette does before and after routing.
type app struct {
	engine *gin.Engine
	cors   corsPolicy
	// v3Document is the v3/openapi.json served, without the paths of the switches that are off.
	v3Document []byte
}

// corsPolicy is Starlette's CORSMiddleware configured with the origins of
// CORS_ALLOWED_ORIGINS ("*" for all), credentials allowed, and every method and header.
type corsPolicy struct {
	allowAll bool
	origins  map[string]bool
}

// newCORSPolicy allows every origin for an empty list (docs/design-concerns.md 9).
func newCORSPolicy(origins []string) corsPolicy {
	p := corsPolicy{allowAll: len(origins) == 0, origins: map[string]bool{}}
	for _, o := range origins {
		if o == "*" {
			p.allowAll = true
		}
		p.origins[o] = true
	}
	return p
}

func (p corsPolicy) allows(origin string) bool { return p.allowAll || p.origins[origin] }

// allMethods is Starlette's ALL_METHODS: CORS allows every method.
const allMethods = "DELETE, GET, HEAD, OPTIONS, PATCH, POST, PUT"

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, hasOrigin := r.Header["Origin"]
	if _, ok := r.Header["Access-Control-Request-Method"]; ok && hasOrigin && r.Method == http.MethodOptions {
		a.cors.preflight(w, r)
		return
	}
	cw := &compatWriter{ResponseWriter: w, policy: a.cors}
	if hasOrigin {
		_, hasCookie := r.Header["Cookie"]
		cw.origin, cw.cors, cw.cookie = r.Header.Get("Origin"), true, hasCookie
	}
	a.engine.ServeHTTP(cw, r)
}

// preflight answers a CORS preflight request before routing, for any path.
func (p corsPolicy) preflight(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	h := w.Header()
	// With credentials allowed, Starlette always answers the exact origin.
	h.Set("Vary", "Origin")
	h.Set("Access-Control-Allow-Methods", allMethods)
	h.Set("Access-Control-Max-Age", "600")
	h.Set("Access-Control-Allow-Credentials", "true")
	var failures []string
	if p.allows(origin) {
		h.Set("Access-Control-Allow-Origin", origin)
	} else {
		failures = append(failures, "origin")
	}
	if !slices.Contains(strings.Split(allMethods, ", "), r.Header.Get("Access-Control-Request-Method")) {
		failures = append(failures, "method")
	}
	if _, ok := r.Header["Access-Control-Request-Headers"]; ok {
		h.Set("Access-Control-Allow-Headers", r.Header.Get("Access-Control-Request-Headers"))
	}
	h.Set("Content-Type", "text/plain; charset=utf-8")
	if len(failures) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("Disallowed CORS " + strings.Join(failures, ", ")))
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

// compatWriter adjusts headers when the response starts: Starlette's JSON responses say
// "application/json" (no charset), FastAPI's 204 responses keep that content type, and the
// CORS middleware adds its headers.
type compatWriter struct {
	http.ResponseWriter
	policy       corsPolicy
	cors, cookie bool
	origin       string
	wrote        bool
}

func (w *compatWriter) WriteHeader(status int) {
	if w.wrote {
		return
	}
	w.wrote = true
	h := w.Header()
	switch ct := h.Get("Content-Type"); {
	case ct == "application/json; charset=utf-8":
		h.Set("Content-Type", "application/json")
	case ct == "" && status == http.StatusNoContent:
		h.Set("Content-Type", "application/json")
	}
	if w.cors && h.Get(noCORSHeader) == "" {
		if w.policy.allowAll {
			h.Set("Access-Control-Allow-Origin", "*")
		}
		h.Set("Access-Control-Allow-Credentials", "true")
		// A request with cookies needs the exact origin instead of "*"; with a list of origins,
		// only a listed one is answered.
		if (w.policy.allowAll && w.cookie) || (!w.policy.allowAll && w.policy.allows(w.origin)) {
			h.Set("Access-Control-Allow-Origin", w.origin)
			h.Add("Vary", "Origin")
		}
	}
	h.Del(noCORSHeader)
	w.ResponseWriter.WriteHeader(status)
}

func (w *compatWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *compatWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *compatWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// noRoute answers a path gin does not route: 405 if another method takes it, a redirect if the
// path with or without a trailing slash exists (Starlette's redirect_slashes), else 404.
// Paths under /api/v3 are answered by v3NoRoute with the routes gin has.
func noRoute(frontend gin.HandlerFunc, routes func() gin.RoutesInfo) gin.HandlerFunc {
	return func(c *gin.Context) {
		if isV3(c) {
			v3NoRoute(c, routes())
			return
		}
		path := c.Request.URL.Path
		if r, ok := firstRoute(path); ok {
			methodNotAllowed(c, r)
			return
		}
		if path != "/" {
			toggled := strings.TrimRight(path, "/")
			if !strings.HasSuffix(path, "/") {
				toggled = path + "/"
			}
			if _, ok := firstRoute(toggled); ok {
				redirectToPath(c, toggled)
				return
			}
		}
		if frontend != nil && !isAPIPath(path) {
			frontend(c)
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"detail": "Not Found"})
	}
}

// noMethod relies on documentedRoutes, not gin's tree: gin also gets here for some
// paths that no route has.
func noMethod(frontend gin.HandlerFunc, routes func() gin.RoutesInfo) gin.HandlerFunc {
	notFound := noRoute(frontend, routes)
	return func(c *gin.Context) {
		if r, ok := firstRoute(c.Request.URL.Path); ok {
			methodNotAllowed(c, r)
			return
		}
		notFound(c)
	}
}

// methodNotAllowed is Starlette's 405: FastAPI makes one route per method, so Allow names the
// method of the first route for the path (the framework's document routes also take HEAD).
func methodNotAllowed(c *gin.Context, r route) {
	allow := r.methods[0]
	if r.bodies == nil {
		allow = strings.Join(r.methods, ", ")
	}
	c.Header("Allow", allow)
	c.JSON(http.StatusMethodNotAllowed, gin.H{"detail": "Method Not Allowed"})
}

// redirectToPath is Starlette's RedirectResponse to the same URL with another path: 307, an
// absolute URL from the Host header, and no body.
func redirectToPath(c *gin.Context, path string) {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	u := scheme + "://" + c.Request.Host + path
	if q := c.Request.URL.RawQuery; q != "" {
		u += "?" + q
	}
	c.Header("Location", pyQuote(u))
	c.Header("Content-Length", "0")
	c.Status(http.StatusTemporaryRedirect)
	c.Writer.WriteHeaderNow()
	c.Abort()
}

// pyQuote is urllib.parse.quote(url, safe=":/%#?=@[]!$&'()*+,;"), as RedirectResponse uses.
func pyQuote(s string) string {
	const safe = ":/%#?=@[]!$&'()*+,;_.-~"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || strings.IndexByte(safe, ch) >= 0 {
			b.WriteByte(ch)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", ch)
	}
	return b.String()
}

// registerDocuments serves the API documents like FastAPI. "/" redirects to /docs unless the
// frontend is served from this server.
func registerDocuments(router *gin.Engine, serveFrontendAtRoot bool) {
	for path, file := range map[string]string{
		"/docs": "docs.html", "/redoc": "redoc.html", "/docs/oauth2-redirect": "oauth2-redirect.html",
	} {
		body := mustRead(file)
		h := func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", body) }
		router.GET(path, h)
		router.HEAD(path, h)
	}
	openapi := func(c *gin.Context) { c.Data(http.StatusOK, "application/json", openAPIDocument) }
	router.GET("/openapi.json", openapi)
	router.HEAD("/openapi.json", openapi)
	if !serveFrontendAtRoot {
		router.GET("/", func(c *gin.Context) {
			c.Header("Location", "/docs")
			c.Header("Content-Length", "0")
			c.Status(http.StatusTemporaryRedirect)
			c.Writer.WriteHeaderNow()
		})
	}
}

const bodyKey = "httpx.body"

// parsedBody is the request body as FastAPI reads it: missing (empty, or JSON null), a JSON value,
// or the raw text when the content type is not JSON.
type parsedBody struct {
	missing bool
	value   any
}

// readBody reads the JSON body before the route's other checks (sign-in included), as FastAPI
// does: a body that cannot be read is answered right away, before a 401.
func readBody(c *gin.Context) {
	if !readsBody(c.Request.Method, c.FullPath()) {
		return
	}
	body, ok := parseRequestBody(c)
	if !ok {
		return
	}
	c.Set(bodyKey, body)
}

// parseRequestBody answers 400 or 422 and returns false if the body cannot be read.
func parseRequestBody(c *gin.Context) (parsedBody, bool) {
	raw, err := readAll(c)
	if err != nil {
		writeServerError(c)
		return parsedBody{}, false
	}
	if len(raw) == 0 {
		return parsedBody{missing: true}, true
	}
	if !isJSONContentType(c.GetHeader("Content-Type")) {
		return parsedBody{value: string(raw)}, true
	}
	v, err := decodePyJSONBytes(raw)
	if je, ok := err.(*pyJSONError); ok {
		Unprocessable(c, []gin.H{{"type": "json_invalid", "loc": []any{"body", je.Pos}, "msg": "JSON decode error",
			"input": gin.H{}, "ctx": gin.H{"error": je.Msg}}})
		return parsedBody{}, false
	}
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": "There was an error parsing the body"})
		return parsedBody{}, false
	}
	return parsedBody{missing: v == nil, value: v}, true
}

// isJSONContentType follows FastAPI: no content type, or application/json or application/*+json.
func isJSONContentType(ct string) bool {
	if ct == "" {
		return true
	}
	mediaType, _, err := mime.ParseMediaType(ct)
	if err != nil {
		return false
	}
	main, sub, _ := strings.Cut(strings.ToLower(mediaType), "/")
	return main == "application" && (sub == "json" || strings.HasSuffix(sub, "+json"))
}

// RouteDifferences compares the routes of a handler made by New with documentedRoutes: missing
// ones (documented only) and extra ones ("METHOD /path" with {} for parameters).
// The development health check is not an API route.
func RouteDifferences(h http.Handler) (missing, extra []string) {
	a, ok := h.(*app)
	if !ok {
		return []string{"(not a handler made by New)"}, nil
	}
	key := func(method string, segments []string) string {
		parts := make([]string, len(segments))
		for i, s := range segments {
			if s == "" {
				s = "{}"
			}
			parts[i] = s
		}
		return method + " /" + strings.Join(parts, "/")
	}
	want := map[string]bool{}
	for _, r := range documentedRoutes {
		for _, m := range r.methods {
			want[key(m, r.segments)] = true
		}
	}
	got := map[string]bool{}
	for _, r := range a.engine.Routes() {
		if r.Path == "/health" || strings.HasPrefix(r.Path, "/static") {
			continue
		}
		got[key(r.Method, splitPath(r.Path))] = true
	}
	for k := range want {
		if !got[k] {
			missing = append(missing, k)
		}
	}
	for k := range got {
		if !want[k] {
			extra = append(extra, k)
		}
	}
	slices.Sort(missing)
	slices.Sort(extra)
	return missing, extra
}

// Routes lists the routes of h as "METHOD /path" with gin's parameters (:id), sorted.
func Routes(h http.Handler) []string {
	a, ok := h.(*app)
	if !ok {
		return nil
	}
	var out []string
	for _, r := range a.engine.Routes() {
		out = append(out, r.Method+" "+r.Path)
	}
	slices.Sort(out)
	return out
}
