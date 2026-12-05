package formatter

import (
	"fmt"

	"github.com/Daavipf/bentopacker/backend/internal/config"
	"github.com/Daavipf/bentopacker/backend/internal/scanner"
)

type Formatter interface {
	Format(result *scanner.ScanResult) (string, error)
}

func GetFormatter(format config.OutputFormat) (Formatter, error) {
	switch format {
	case config.FormatXML:
		return &XMLFormatter{}, nil
	case config.FormatMarkdown:
		return &MarkdownFormatter{}, nil
	default:
		return nil, fmt.Errorf("formato não suportado: %s", format)
	}
}
