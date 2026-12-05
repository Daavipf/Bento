package filter

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/Daavipf/bentopacker/backend/internal/config"
	ignore "github.com/sabhiram/go-gitignore"
)

type Engine struct {
	opts      config.PackOptions
	gitIgnore *ignore.GitIgnore
	customIgn *ignore.GitIgnore
	selected  map[string]bool
	hasSelect bool
}

func NewEngine(opts config.PackOptions) (*Engine, error) {
	e := &Engine{
		opts:      opts,
		hasSelect: len(opts.SelectedPaths) > 0,
	}

	if opts.RespectGitignore {
		giPath := filepath.Join(opts.RootPath, ".gitignore")
		if _, err := os.Stat(giPath); err == nil {
			gi, err := ignore.CompileIgnoreFile(giPath)
			if err == nil {
				e.gitIgnore = gi
			}
		}
	}

	if len(opts.CustomIgnores) > 0 {
		e.customIgn = ignore.CompileIgnoreLines(opts.CustomIgnores...)
	}

	if e.hasSelect {
		e.selected = make(map[string]bool, len(opts.SelectedPaths))
		for _, p := range opts.SelectedPaths {
			e.selected[filepath.ToSlash(p)] = true
		}
	}

	return e, nil
}

// ShouldIgnore avalia apenas exclusões arquiteturais (.gitignore, padrões ignorados e ocultos).
func (e *Engine) ShouldIgnore(relPath string, isDir bool) bool {
	relSlash := filepath.ToSlash(relPath)
	if relSlash == "." || relSlash == "" {
		return false
	}

	base := filepath.Base(relSlash)
	if !e.opts.IncludeHidden && strings.HasPrefix(base, ".") && base != ".gitignore" && base != ".env.example" {
		return true
	}

	checkPath := relSlash
	if isDir {
		checkPath += "/"
	}

	if e.customIgn != nil && (e.customIgn.MatchesPath(relSlash) || e.customIgn.MatchesPath(checkPath)) {
		return true
	}

	if e.gitIgnore != nil && (e.gitIgnore.MatchesPath(relSlash) || e.gitIgnore.MatchesPath(checkPath)) {
		return true
	}

	return false
}

// IsSelected indica se o conteúdo do arquivo deve ser incluído nos compartimentos empacotados.
func (e *Engine) IsSelected(relPath string) bool {
	if !e.hasSelect {
		return true
	}
	return e.selected[filepath.ToSlash(relPath)]
}

func IsBinary(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	sampleSize := min(len(data), 8192)
	sample := data[:sampleSize]

	if bytes.IndexByte(sample, 0) != -1 {
		return true
	}
	return !utf8.Valid(sample)
}
