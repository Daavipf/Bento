package metadata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Daavipf/bentopacker/backend/internal/config"
)

const MetaFileName = "bento.meta.json"

var symbolPatterns = map[string]*regexp.Regexp{
	"go":         regexp.MustCompile(`(?m)^func\s+(?:\([^)]+\)\s+)?([A-Za-z0-9_]+)\s*\(`),
	"typescript": regexp.MustCompile(`(?m)^(?:export\s+)?(?:default\s+)?(?:async\s+)?(?:function|class|interface|type|const)\s+([A-Za-z0-9_]+)`),
	"javascript": regexp.MustCompile(`(?m)^(?:export\s+)?(?:default\s+)?(?:async\s+)?(?:function|class)\s+([A-Za-z0-9_]+)`),
	"python":     regexp.MustCompile(`(?m)^(?:async\s+)?(?:def|class)\s+([A-Za-z0-9_]+)`),
	"rust":       regexp.MustCompile(`(?m)^(?:pub(?:\([^)]+\))?\s+)?(?:async\s+)?(?:fn|struct|enum|trait)\s+([A-Za-z0-9_]+)`),
	"java":       regexp.MustCompile(`(?m)^(?:public|private|protected)?\s*(?:static\s+)?(?:class|interface|enum|record)\s+([A-Za-z0-9_]+)`),
}

// LoadRepoMetadata lê o arquivo bento.meta.json na raiz do repositório, se existir.
func LoadRepoMetadata(rootPath string) config.RepoMetadata {
	meta := config.RepoMetadata{
		Files: make(map[string]config.FileMetadata),
	}
	raw, err := os.ReadFile(filepath.Join(rootPath, MetaFileName))
	if err != nil {
		return meta
	}
	_ = json.Unmarshal(raw, &meta)
	if meta.Files == nil {
		meta.Files = make(map[string]config.FileMetadata)
	}
	return meta
}

// UpsertFileMetadata atualiza ou remove a descrição de um caminho específico no bento.meta.json.
func UpsertFileMetadata(rootPath, relPath, description string, methods []string) (config.RepoMetadata, error) {
	meta := LoadRepoMetadata(rootPath)
	cleanPath := filepath.ToSlash(strings.TrimSpace(relPath))
	cleanDesc := strings.TrimSpace(description)

	if cleanDesc == "" && len(methods) == 0 {
		delete(meta.Files, cleanPath)
	} else {
		meta.Files[cleanPath] = config.FileMetadata{
			Description: cleanDesc,
			Methods:     methods,
		}
	}

	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return meta, err
	}
	if err := os.WriteFile(filepath.Join(rootPath, MetaFileName), data, 0644); err != nil {
		return meta, err
	}
	return meta, nil
}

// ExtractSymbols identifica funções, classes, tipos e métodos declarados no arquivo.
func ExtractSymbols(language, content string) []string {
	re, ok := symbolPatterns[language]
	if !ok {
		return nil
	}
	matches := re.FindAllStringSubmatch(content, 15)
	seen := make(map[string]bool)
	var symbols []string
	for _, m := range matches {
		if len(m) > 1 && !seen[m[1]] {
			seen[m[1]] = true
			symbols = append(symbols, m[1])
		}
	}
	return symbols
}

// ExtractHeaderComment captura o primeiro bloco de comentário no topo do arquivo como fallback.
func ExtractHeaderComment(content string) string {
	lines := strings.Split(content, "\n")
	var comments []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if len(comments) > 0 {
				break
			}
			continue
		}
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
			clean := strings.TrimSpace(strings.TrimLeft(trimmed, "/#"))
			if clean != "" && !strings.HasPrefix(clean, "package ") && !strings.HasPrefix(clean, "!") {
				comments = append(comments, clean)
			}
			continue
		}
		break
	}
	joined := strings.Join(comments, " ")
	if len(joined) > 140 {
		return joined[:137] + "..."
	}
	return joined
}
