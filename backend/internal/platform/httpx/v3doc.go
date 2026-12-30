package httpx

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

// v3/openapi.json is written by hand (ADR-018 §6). V3RouteDifferences keeps its paths in step with
// the routes.
//
//go:embed v3/openapi.json
var v3Document []byte

const v3DocumentPath = V3Prefix + "/openapi.json"

// switchKey marks a path of v3/openapi.json that is served only while a switch is on (its value is
// the switch's environment variable). While the switch is off, neither the routes nor the document
// show the path.
const switchKey = "x-switch"

// switchesOf are the switches a path may name, and whether each is on.
func switchesOf(cfg config.Config) map[string]bool {
	return map[string]bool{"SECRETS_ENABLED": cfg.Secrets.Enabled, "OIDC_ENABLED": cfg.OIDC.Enabled, "TOKEN_GRANTS_ENABLED": cfg.TokenGrantsEnabled}
}

// v3DocumentFor is v3/openapi.json without the paths of the switches that are off (or unknown).
func v3DocumentFor(cfg config.Config) []byte {
	var doc map[string]json.RawMessage
	var paths map[string]map[string]json.RawMessage
	if json.Unmarshal(v3Document, &doc) != nil || json.Unmarshal(doc["paths"], &paths) != nil {
		return v3Document // the tests read the document and fail on it
	}
	switches := switchesOf(cfg)
	removed := false
	for p, item := range paths {
		var name string
		if raw, ok := item[switchKey]; ok && (json.Unmarshal(raw, &name) != nil || !switches[name]) {
			delete(paths, p)
			removed = true
		}
	}
	if !removed {
		return v3Document
	}
	doc["paths"], _ = json.Marshal(paths)
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return v3Document
	}
	return out
}

func registerV3Document(router *gin.Engine, document []byte) {
	router.GET(v3DocumentPath, func(c *gin.Context) { c.Data(http.StatusOK, "application/json", document) })
}

// V3RouteDifferences compares the routes under /api/v3 of a handler made by New with the paths of
// the v3/openapi.json it serves, as "METHOD /api/v3/path" with {} for parameters: routes the
// document lacks and operations no route serves.
func V3RouteDifferences(h http.Handler) (undocumented, unserved []string) {
	a, ok := h.(*app)
	if !ok {
		return []string{"(not a handler made by New)"}, nil
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(a.v3Document, &doc); err != nil {
		return []string{"(v3/openapi.json: " + err.Error() + ")"}, nil
	}
	key := func(method, path string) string {
		segments := splitPath(path)
		for i, s := range segments {
			if s == "" {
				segments[i] = "{}"
			}
		}
		return strings.ToUpper(method) + " /" + strings.Join(segments, "/")
	}
	documented := map[string]bool{}
	for p, ops := range doc.Paths {
		for m := range ops {
			if m == "parameters" || m == "summary" || m == "description" || m == "servers" || m == switchKey {
				continue
			}
			documented[key(m, V3Prefix+p)] = true
		}
	}
	served := map[string]bool{}
	for _, r := range a.engine.Routes() {
		if (r.Path == V3Prefix || strings.HasPrefix(r.Path, V3Prefix+"/")) && r.Path != v3DocumentPath {
			served[key(r.Method, r.Path)] = true
		}
	}
	for k := range served {
		if !documented[k] {
			undocumented = append(undocumented, k)
		}
	}
	for k := range documented {
		if !served[k] {
			unserved = append(unserved, k)
		}
	}
	slices.Sort(undocumented)
	slices.Sort(unserved)
	return undocumented, unserved
}
