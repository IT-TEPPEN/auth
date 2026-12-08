package httpx

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

// v3/openapi.json is written by hand (ADR-018 §6). V3RouteDifferences keeps its paths in step with
// the routes.
//
//go:embed v3/openapi.json
var v3Document []byte

const v3DocumentPath = V3Prefix + "/openapi.json"

func registerV3Document(router *gin.Engine) {
	router.GET(v3DocumentPath, func(c *gin.Context) { c.Data(http.StatusOK, "application/json", v3Document) })
}

// V3RouteDifferences compares the routes under /api/v3 of a handler made by New with the paths of
// v3/openapi.json, as "METHOD /api/v3/path" with {} for parameters: routes the document lacks and
// operations no route serves.
func V3RouteDifferences(h http.Handler) (undocumented, unserved []string) {
	a, ok := h.(*app)
	if !ok {
		return []string{"(not a handler made by New)"}, nil
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(v3Document, &doc); err != nil {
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
			if m == "parameters" || m == "summary" || m == "description" || m == "servers" {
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
