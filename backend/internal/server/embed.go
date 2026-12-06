package server

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:ui_dist
var embeddedUIFiles embed.FS

// spaHandler serve os estáticos embarcados do React/Vite com fallback para index.html.
func spaHandler() http.Handler {
	subFS, err := fs.Sub(embeddedUIFiles, "ui_dist")
	if err != nil {
		return http.NotFoundHandler()
	}

	fileServer := http.FileServer(http.FS(subFS))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Evita interceptar chamadas /api/* não encontradas
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		cleanPath := strings.TrimPrefix(r.URL.Path, "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}

		// Se o arquivo existir no bundle embarcado (JS, CSS, SVG, index.html), serve diretamente
		if info, err := fs.Stat(subFS, cleanPath); err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}

		// Verifica se o bundle real foi embarcado (além do .gitkeep)
		if _, err := fs.Stat(subFS, "index.html"); err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("Web UI não embarcada neste binário. Execute 'make build' na raiz do projeto."))
			return
		}

		// SPA Fallback para rotas do frontend
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})
}
