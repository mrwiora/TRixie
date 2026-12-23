// Package web serves the finder pages, the web app and the REST API.
package web

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"trixie/internal/core"
)

//go:embed templates/*.html
var templateFiles embed.FS

// The built web app; empty until "make web" has run.
//
//go:embed all:dist
var appFiles embed.FS

type server struct {
	core      *core.Service
	publicURL string
	version   string
	pages     *template.Template
}

// NewHandler serves everything. publicURL is the origin printed on stickers.
func NewHandler(service *core.Service, publicURL, version string) http.Handler {
	s := &server{service, publicURL, version, template.Must(template.ParseFS(templateFiles, "templates/*.html"))}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /i/{token}", s.sticker)
	mux.HandleFunc("GET /I/{token}", s.sticker)
	mux.HandleFunc("/", s.notFound)
	mux.Handle("GET /app/", appHandler())
	s.registerAPI(mux)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("X-Frame-Options", "DENY")
		// TRixie 1 stickers may use any path, so the signature decides.
		if signature := r.URL.Query().Get("sig"); signature != "" && r.Method == http.MethodGet && !strings.HasPrefix(r.URL.Path, "/api/") {
			s.legacySticker(w, r, signature)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// PairingLink opens the web app and connects it to a workspace. The secret is
// in the fragment, which browsers never send to a server.
func PairingLink(publicURL, secret string) string { return publicURL + "/app/#pair=" + secret }

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	if _, err := s.core.Lookup(r.Context(), "health"); err != nil && err != core.ErrNotFound {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok\n"))
}

func appHandler() http.Handler {
	files, err := fs.Sub(appFiles, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.StripPrefix("/app/", http.FileServerFS(files))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(files, "index.html"); err != nil {
			http.Error(w, "The web app is not part of this build. Run \"make web\" first.", http.StatusNotFound)
			return
		}
		// The app may connect to other TRixie servers, hence connect-src.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; "+
			"style-src 'self' 'unsafe-inline'; connect-src *; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if strings.HasPrefix(r.URL.Path, "/app/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fileServer.ServeHTTP(w, r)
	})
}
