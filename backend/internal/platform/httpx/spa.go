package httpx

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// spaHandler serves the built frontend (Vite's dist): a file that exists is served as it is, and
// any other page path gets index.html, where the app's router takes over. Files under assets/
// have a content hash in their names, so browsers may keep them; index.html is always revalidated
// so that a new release is picked up.
func spaHandler(dir string) gin.HandlerFunc {
	index := filepath.Join(dir, "index.html")
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.JSON(http.StatusNotFound, gin.H{"detail": "Not Found"})
			return
		}
		// path.Clean keeps the file inside dir ("/../x" becomes "/x").
		p := path.Clean("/" + c.Request.URL.Path)
		if p != "/" {
			file := filepath.Join(dir, filepath.FromSlash(p))
			if info, err := os.Stat(file); err == nil && !info.IsDir() {
				if strings.HasPrefix(p, "/assets/") {
					c.Header("Cache-Control", "public, max-age=31536000, immutable")
				}
				c.File(file)
				return
			}
		}
		c.Header("Cache-Control", "no-cache")
		c.File(index)
	}
}

// isAPIPath: paths under /api are never pages, so they keep the API's JSON 404.
func isAPIPath(p string) bool { return p == "/api" || strings.HasPrefix(p, "/api/") }
