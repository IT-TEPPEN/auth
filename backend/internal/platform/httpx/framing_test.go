package httpx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

func TestScreensStayOutOfFramesWithOIDC(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>app</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{false, true} {
		h := testApp(t, config.Config{FrontendDir: dir, OIDC: config.OIDCConfig{Enabled: enabled}})
		for _, path := range []string{"/consent?authorization_request=x", "/api/health-check"} {
			rec := serve(h, "GET", path, "", nil)
			csp, xfo := rec.Header().Get("Content-Security-Policy"), rec.Header().Get("X-Frame-Options")
			if enabled && (csp != "frame-ancestors 'none'" || xfo != "DENY") || !enabled && (csp != "" || xfo != "") {
				t.Errorf("OIDC %v, GET %s: Content-Security-Policy %q, X-Frame-Options %q", enabled, path, csp, xfo)
			}
		}
	}
}
