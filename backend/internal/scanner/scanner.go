package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Daavipf/bentopacker/backend/internal/config"
	"github.com/Daavipf/bentopacker/backend/internal/filter"
	"github.com/Daavipf/bentopacker/backend/internal/metadata"
)

type FileNode struct {
	Name        string      `json:"name"`
	Path        string      `json:"path"`
	IsDir       bool        `json:"isDir"`
	Size        int64       `json:"size"`
	Tokens      int         `json:"tokens"`
	Language    string      `json:"language"`
	Description string      `json:"description,omitempty"`
	Methods     []string    `json:"methods,omitempty"`
	Content     string      `json:"-"`
	Children    []*FileNode `json:"children,omitempty"`
}

type ScanResult struct {
	RootName      string      `json:"rootName"`
	TreeASCII     string      `json:"treeAscii"`
	Tree          *FileNode   `json:"tree"`
	Files         []*FileNode `json:"files"`
	TotalFiles    int         `json:"totalFiles"`
	TotalBytes    int64       `json:"totalBytes"`
	EstimatedTkns int         `json:"estimatedTokens"`
	SkippedFiles  []string    `json:"skippedFiles"`
}

var multiNewlineRegex = regexp.MustCompile(`\n{3,}`)

func Scan(opts config.PackOptions) (*ScanResult, error) {
	absRoot, err := filepath.Abs(opts.RootPath)
	if err != nil {
		return nil, fmt.Errorf("caminho inválido: %w", err)
	}
	opts.RootPath = absRoot

	eng, err := filter.NewEngine(opts)
	if err != nil {
		return nil, err
	}

	repoMeta := metadata.LoadRepoMetadata(absRoot)

	rootName := filepath.Base(absRoot)
	rootNode := &FileNode{
		Name:  rootName,
		Path:  "",
		IsDir: true,
	}

	dirMap := map[string]*FileNode{"": rootNode}
	allFiles := make([]*FileNode, 0)
	skipped := make([]string, 0)
	var totalBytes int64
	var totalTokens int

	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		relPath, err := filepath.Rel(absRoot, path)
		if err != nil || relPath == "." {
			return nil
		}
		relSlash := filepath.ToSlash(relPath)

		if eng.ShouldIgnore(relSlash, d.IsDir()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		parentRel := filepath.ToSlash(filepath.Dir(relSlash))
		if parentRel == "." {
			parentRel = ""
		}

		if d.IsDir() {
			node := &FileNode{
				Name:  d.Name(),
				Path:  relSlash,
				IsDir: true,
			}
			if manual, ok := repoMeta.Files[relSlash]; ok {
				node.Description = manual.Description
			}
			dirMap[relSlash] = node
			if parent, ok := dirMap[parentRel]; ok {
				parent.Children = append(parent.Children, node)
			}
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		lang := detectLanguage(d.Name())
		treeNode := &FileNode{
			Name:     d.Name(),
			Path:     relSlash,
			IsDir:    false,
			Size:     info.Size(),
			Language: lang,
		}

		// Aplica metadado manual se existir no bento.meta.json
		if manual, ok := repoMeta.Files[relSlash]; ok {
			treeNode.Description = manual.Description
			if len(manual.Methods) > 0 {
				treeNode.Methods = manual.Methods
			}
		}

		if parent, ok := dirMap[parentRel]; ok {
			parent.Children = append(parent.Children, treeNode)
		}

		isSelected := eng.IsSelected(relSlash)

		// Se não estiver selecionado e não precisarmos extrair metadados automáticos, encerra aqui
		if !isSelected && !opts.IncludeMetadata {
			return nil
		}

		if opts.MaxFileSizeKB > 0 && info.Size() > opts.MaxFileSizeKB*1024 {
			if isSelected {
				skipped = append(skipped, fmt.Sprintf("%s (excede %dKB)", relSlash, opts.MaxFileSizeKB))
			}
			return nil
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			if isSelected {
				skipped = append(skipped, fmt.Sprintf("%s (erro leitura)", relSlash))
			}
			return nil
		}

		if filter.IsBinary(raw) {
			if isSelected {
				skipped = append(skipped, fmt.Sprintf("%s (binário)", relSlash))
			}
			return nil
		}

		rawStr := string(raw)

		// Extração automática de símbolos e comentário de cabeçalho
		if len(treeNode.Methods) == 0 {
			treeNode.Methods = metadata.ExtractSymbols(lang, rawStr)
		}
		if treeNode.Description == "" {
			treeNode.Description = metadata.ExtractHeaderComment(rawStr)
		}

		// Se o arquivo está desmarcado na UI, mantém apenas os metadados na árvore
		if !isSelected {
			return nil
		}

		content := rawStr
		if opts.CompressSpaces {
			content = compactWhitespace(content)
		}

		tokens := estimateTokens(content)
		treeNode.Size = int64(len(content))
		treeNode.Tokens = tokens
		treeNode.Content = content

		allFiles = append(allFiles, treeNode)
		totalBytes += treeNode.Size
		totalTokens += tokens
		return nil
	})

	if err != nil {
		return nil, err
	}

	sortTree(rootNode)
	pruneEmptyDirs(rootNode)

	var treeBuilder strings.Builder
	treeBuilder.WriteString(rootName + "/\n")
	renderASCII(rootNode.Children, "", opts.IncludeMetadata, &treeBuilder)

	return &ScanResult{
		RootName:      rootName,
		TreeASCII:     treeBuilder.String(),
		Tree:          rootNode,
		Files:         allFiles,
		TotalFiles:    len(allFiles),
		TotalBytes:    totalBytes,
		EstimatedTkns: totalTokens,
		SkippedFiles:  skipped,
	}, nil
}

func compactWhitespace(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t\r")
	}
	joined := strings.Join(lines, "\n")
	return strings.TrimSpace(multiNewlineRegex.ReplaceAllString(joined, "\n\n"))
}

func estimateTokens(s string) int {
	if len(s) == 0 {
		return 0
	}
	return (len(s) + 3) / 4
}

func sortTree(n *FileNode) {
	sort.Slice(n.Children, func(i, j int) bool {
		if n.Children[i].IsDir != n.Children[j].IsDir {
			return n.Children[i].IsDir
		}
		return strings.ToLower(n.Children[i].Name) < strings.ToLower(n.Children[j].Name)
	})
	for _, child := range n.Children {
		if child.IsDir {
			sortTree(child)
		}
	}
}

func pruneEmptyDirs(n *FileNode) bool {
	if !n.IsDir {
		return true
	}
	kept := make([]*FileNode, 0)
	for _, child := range n.Children {
		if pruneEmptyDirs(child) {
			kept = append(kept, child)
		}
	}
	n.Children = kept
	return len(n.Children) > 0
}

func renderASCII(nodes []*FileNode, prefix string, includeMeta bool, sb *strings.Builder) {
	for i, node := range nodes {
		isLast := i == len(nodes)-1
		connector := "├── "
		nextPrefix := prefix + "│   "
		if isLast {
			connector = "└── "
			nextPrefix = prefix + "    "
		}

		suffix := ""
		if node.IsDir {
			suffix = "/"
		}

		metaAnnotation := ""
		if includeMeta {
			var parts []string
			if node.Description != "" {
				parts = append(parts, node.Description)
			}
			if !node.IsDir && len(node.Methods) > 0 {
				parts = append(parts, fmt.Sprintf("[symbols: %s]", strings.Join(node.Methods, ", ")))
			}
			if len(parts) > 0 {
				metaAnnotation = " — " + strings.Join(parts, " ")
			}
		}

		sb.WriteString(prefix + connector + node.Name + suffix + metaAnnotation + "\n")

		if node.IsDir && len(node.Children) > 0 {
			renderASCII(node.Children, nextPrefix, includeMeta, sb)
		}
	}
}

func detectLanguage(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".go":
		return "go"
	case ".ts", ".tsx":
		return "typescript"
	case ".js", ".jsx", ".mjs":
		return "javascript"
	case ".py":
		return "python"
	case ".rs":
		return "rust"
	case ".java":
		return "java"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".md":
		return "markdown"
	case ".sql":
		return "sql"
	case ".html":
		return "html"
	case ".css":
		return "css"
	case ".sh":
		return "bash"
	default:
		return strings.TrimPrefix(ext, ".")
	}
}
