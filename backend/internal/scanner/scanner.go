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
)

type FileNode struct {
	Name     string      `json:"name"`
	Path     string      `json:"path"`
	IsDir    bool        `json:"isDir"`
	Size     int64       `json:"size"`
	Tokens   int         `json:"tokens"`
	Language string      `json:"language"`
	Content  string      `json:"-"`
	Children []*FileNode `json:"children,omitempty"`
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

		// Adiciona o nó à árvore arquitetural completa do projeto
		treeNode := &FileNode{
			Name:     d.Name(),
			Path:     relSlash,
			IsDir:    false,
			Size:     info.Size(),
			Language: detectLanguage(d.Name()),
		}

		if parent, ok := dirMap[parentRel]; ok {
			parent.Children = append(parent.Children, treeNode)
		}

		// Se o arquivo foi desmarcado na UI, mantém na árvore geral mas omite o conteúdo
		if !eng.IsSelected(relSlash) {
			return nil
		}

		if opts.MaxFileSizeKB > 0 && info.Size() > opts.MaxFileSizeKB*1024 {
			skipped = append(skipped, fmt.Sprintf("%s (excede %dKB)", relSlash, opts.MaxFileSizeKB))
			return nil
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			skipped = append(skipped, fmt.Sprintf("%s (erro leitura)", relSlash))
			return nil
		}

		if filter.IsBinary(raw) {
			skipped = append(skipped, fmt.Sprintf("%s (binário)", relSlash))
			return nil
		}

		content := string(raw)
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
	renderASCII(rootNode.Children, "", &treeBuilder)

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
	// Heurística padrão para código-fonte (~3.7 caracteres por token)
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

func renderASCII(nodes []*FileNode, prefix string, sb *strings.Builder) {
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
		sb.WriteString(prefix + connector + node.Name + suffix + "\n")

		if node.IsDir && len(node.Children) > 0 {
			renderASCII(node.Children, nextPrefix, sb)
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
