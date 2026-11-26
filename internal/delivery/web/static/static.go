package static

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
)

//go:embed app.css htmx.min.js
var files embed.FS

// versions holds a short hash of each file, computed once from the embedded content.
var versions = hashFiles()

func hashFiles() map[string]string {
	v := map[string]string{}
	entries, _ := fs.ReadDir(files, ".")
	for _, e := range entries {
		data, _ := fs.ReadFile(files, e.Name())
		sum := sha256.Sum256(data)
		v[e.Name()] = hex.EncodeToString(sum[:4])
	}
	return v
}

// URL returns the path of an asset with its content hash: a new build gets a new
// URL, so browsers can cache every version forever.
func URL(name string) string {
	return "/static/" + name + "?v=" + versions[name]
}

// Handler serves the embedded assets under /static/.
func Handler() http.Handler {
	files := http.FileServerFS(files)
	return http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("v") != "" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	}))
}
