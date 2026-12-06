package config

type OutputFormat string

const (
	FormatMarkdown OutputFormat = "markdown"
	FormatXML      OutputFormat = "xml"
)

type FileMetadata struct {
	Description string   `json:"description"`
	Methods     []string `json:"methods,omitempty"`
}

type RepoMetadata struct {
	Files map[string]FileMetadata `json:"files"`
}

type PackOptions struct {
	RootPath         string       `json:"rootPath"`
	Format           OutputFormat `json:"format"`
	IncludeHidden    bool         `json:"includeHidden"`
	RespectGitignore bool         `json:"respectGitignore"`
	StripComments    bool         `json:"stripComments"`
	CompressSpaces   bool         `json:"compressSpaces"`
	IncludeMetadata  bool         `json:"includeMetadata"`
	MaxFileSizeKB    int64        `json:"maxFileSizeKB"`
	CustomIgnores    []string     `json:"customIgnores"`
	SelectedPaths    []string     `json:"selectedPaths"` // Opcional: filtra subconjunto escolhido na UI
}

func DefaultOptions(root string) PackOptions {
	return PackOptions{
		RootPath:         root,
		Format:           FormatXML,
		IncludeHidden:    false,
		RespectGitignore: true,
		StripComments:    false,
		CompressSpaces:   false,
		MaxFileSizeKB:    512, // Ignora arquivos maiores que 512KB por padrão
		CustomIgnores: []string{
			".git",
			"node_modules",
			"vendor",
			"dist",
			"build",
			".next",
			"__pycache__",
			".DS_Store",
			"package-lock.json",
			"yarn.lock",
			"pnpm-lock.yaml",
			"go.sum",
		},
	}
}
