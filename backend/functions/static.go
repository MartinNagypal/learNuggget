package functions

import (
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
)

func init() {
	// Go does not know this extension; browsers expect it for the PWA manifest
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

// NewAppHandler combines the API and the built frontend into one server,
// used when STATIC_DIR is set (e.g. in the Docker image):
//
//	/api/...  -> API (the /api prefix is removed, like the Vite proxy does)
//	/...      -> files from staticDir; unknown paths get index.html
func NewAppHandler(api http.Handler, staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", api))

	files := http.FileServer(http.Dir(staticDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// path.Clean with a leading "/" removes "..", so nothing outside staticDir is reachable
		cleanPath := path.Clean("/" + r.URL.Path)
		info, statErr := os.Stat(filepath.Join(staticDir, filepath.FromSlash(cleanPath)))
		if statErr != nil || info.IsDir() {
			http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
	return mux
}
