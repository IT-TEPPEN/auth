package httpx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

func TestServesTheFrontend(t *testing.T) {
	dir := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>app</html>"), 0o644))
	must(os.Mkdir(filepath.Join(dir, "assets"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "assets", "index-abc.js"), []byte("js"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "favicon.ico"), []byte("ico"), 0o644))
	h := testApp(t, config.Config{FrontendDir: dir})

	for _, c := range []struct{ path, body, cache string }{
		{"/", "<html>app</html>", "no-cache"},
		{"/admin/users", "<html>app</html>", "no-cache"},
		{"/sign-in?redirect_uri=x", "<html>app</html>", "no-cache"},
		{"/assets/index-abc.js", "js", "public, max-age=31536000, immutable"},
		{"/favicon.ico", "ico", ""},
	} {
		rec := serve(h, "GET", c.path, "", nil)
		if rec.Code != 200 || rec.Body.String() != c.body || rec.Header().Get("Cache-Control") != c.cache {
			t.Errorf("GET %s: %d %q cache=%q", c.path, rec.Code, rec.Body.String(), rec.Header().Get("Cache-Control"))
		}
	}
	// Nothing outside the directory is served.
	for _, p := range []string{"/../../etc/passwd", "/assets/../../spa_test.go", "/%2e%2e/%2e%2e/etc/passwd"} {
		rec := serve(h, "GET", p, "", nil)
		if body := rec.Body.String(); body != "<html>app</html>" && rec.Code == 200 {
			t.Errorf("GET %s served %q", p, body)
		}
	}
	// The API and its documents are not pages.
	for path, want := range map[string]int{"/api/no-such-endpoint": 404, "/api": 404, "/docs": 200, "/openapi.json": 200} {
		rec := serve(h, "GET", path, "", nil)
		if rec.Code != want || rec.Body.String() == "<html>app</html>" {
			t.Errorf("GET %s: %d %q", path, rec.Code, rec.Body.String())
		}
	}
	if rec := serve(h, "POST", "/admin/users", "", nil); rec.Code != 404 {
		t.Errorf("POST to a page path: %d", rec.Code)
	}
}
