package formatter

import (
	"fmt"
	"strings"
	"time"

	"github.com/Daavipf/bentopacker/backend/internal/scanner"
)

type XMLFormatter struct{}

func (x *XMLFormatter) Format(res *scanner.ScanResult) (string, error) {
	var sb strings.Builder

	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(&sb, "<repository name=%q generated_at=%q total_files=\"%d\" estimated_tokens=\"%d\">\n",
		res.RootName,
		time.Now().UTC().Format(time.RFC3339),
		res.TotalFiles,
		res.EstimatedTkns,
	)

	sb.WriteString("  <directory_structure>\n")
	sb.WriteString(res.TreeASCII)
	sb.WriteString("  </directory_structure>\n\n")

	sb.WriteString("  <files>\n")
	for _, f := range res.Files {
		fmt.Fprintf(&sb, "    <file path=%q language=%q bytes=\"%d\" tokens=\"%d\">\n",
			f.Path, f.Language, f.Size, f.Tokens)
		// Uso de CDATA evita poluição de entidades XML (&lt;, &amp;) economizando tokens
		safeContent := strings.ReplaceAll(f.Content, "]]>", "]]]]><![CDATA[>")
		sb.WriteString("<![CDATA[\n")
		sb.WriteString(safeContent)
		if !strings.HasSuffix(safeContent, "\n") {
			sb.WriteString("\n")
		}
		sb.WriteString("]]>\n")
		sb.WriteString("    </file>\n")
	}
	sb.WriteString("  </files>\n")
	sb.WriteString("</repository>\n")

	return sb.String(), nil
}
