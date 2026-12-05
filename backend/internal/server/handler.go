package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/Daavipf/bentopacker/backend/internal/config"
	"github.com/Daavipf/bentopacker/backend/internal/formatter"
	"github.com/Daavipf/bentopacker/backend/internal/scanner"
)

type PackResponse struct {
	Meta    *scanner.ScanResult `json:"meta"`
	Content string              `json:"content"`
}

func NewRouter(defaultRoot string) http.Handler {
	mux := http.NewServeMux()

	// Retorna a estrutura de diretórios e metadados sem o conteúdo pesado
	mux.HandleFunc("POST /api/scan", func(w http.ResponseWriter, r *http.Request) {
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

	// Executa o parsing completo e retorna o conteúdo compactado (XML ou Markdown)
	mux.HandleFunc("POST /api/pack", func(w http.ResponseWriter, r *http.Request) {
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

	// Endpoint auxiliar para sugerir diretório atual
	mux.HandleFunc("GET /api/info", func(w http.ResponseWriter, r *http.Request) {
		cwd, _ := os.Getwd()
		if defaultRoot != "" {
			cwd = defaultRoot
		}
		writeJSON(w, map[string]string{"defaultPath": cwd})
	})

	return withCORS(mux)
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
