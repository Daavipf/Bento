package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Daavipf/bentopacker/backend/internal/config"
	"github.com/Daavipf/bentopacker/backend/internal/formatter"
	"github.com/Daavipf/bentopacker/backend/internal/metadata"
	"github.com/Daavipf/bentopacker/backend/internal/scanner"
)

type PackResponse struct {
	Meta    *scanner.ScanResult `json:"meta"`
	Content string              `json:"content"`
}

type UpdateMetadataRequest struct {
	RootPath    string   `json:"rootPath"`
	Path        string   `json:"path"`
	Description string   `json:"description"`
	Methods     []string `json:"methods,omitempty"`
}

func NewRouter(defaultRoot string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/scan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		var opts config.PackOptions
		if err := json.NewDecoder(r.Body).Decode(&opts); err != nil {
			opts = config.DefaultOptions(defaultRoot)
		}
		if opts.RootPath == "" {
			opts.RootPath = defaultRoot
		}

		res, err := scanner.Scan(opts)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		writeJSON(w, res)
	})

	mux.HandleFunc("/api/pack", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		var opts config.PackOptions
		if err := json.NewDecoder(r.Body).Decode(&opts); err != nil {
			writeJSONError(w, "payload inválido", http.StatusBadRequest)
			return
		}
		if opts.RootPath == "" {
			opts.RootPath = defaultRoot
		}
		if opts.Format == "" {
			opts.Format = config.FormatXML
		}

		res, err := scanner.Scan(opts)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		fmtr, err := formatter.GetFormatter(opts.Format)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		output, err := fmtr.Format(res)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSON(w, PackResponse{
			Meta:    res,
			Content: output,
		})
	})

	mux.HandleFunc("/api/metadata", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		var req UpdateMetadataRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, "payload inválido", http.StatusBadRequest)
			return
		}

		root := req.RootPath
		if root == "" {
			root = defaultRoot
		}
		absRoot, err := filepath.Abs(root)
		if err != nil {
			writeJSONError(w, "caminho raiz inválido", http.StatusBadRequest)
			return
		}
		if req.Path == "" {
			writeJSONError(w, "o campo 'path' do arquivo ou diretório é obrigatório", http.StatusBadRequest)
			return
		}

		updated, err := metadata.UpsertFileMetadata(absRoot, req.Path, req.Description, req.Methods)
		if err != nil {
			writeJSONError(w, fmt.Sprintf("erro ao salvar metadados: %v", err), http.StatusInternalServerError)
			return
		}

		writeJSON(w, updated)
	})

	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		cwd, _ := os.Getwd()
		if defaultRoot != "" {
			if abs, err := filepath.Abs(defaultRoot); err == nil {
				cwd = abs
			}
		}
		writeJSON(w, map[string]string{
			"defaultPath": cwd,
			"version":     "v1.0.0",
		})
	})

	// Serve a interface Web React embarcada via go:embed
	mux.Handle("/", spaHandler())

	return withRequestLog(withCORS(mux))
}

func withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			start := time.Now()
			next.ServeHTTP(w, r)
			log.Printf("[API] %-4s %-16s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": fmt.Sprint(msg)})
}
