package formatter

import (
	"fmt"
	"strings"

	"github.com/Daavipf/bentopacker/backend/internal/scanner"
)

type MarkdownFormatter struct{}

func (m *MarkdownFormatter) Format(res *scanner.ScanResult) (string, error) {
	var sb strings.Builder

	fmt.Fprintf(&sb, "# Repository Context: %s\n\n", res.RootName)
	fmt.Fprintf(&sb, "- **Total Files:** %d\n", res.TotalFiles)
	fmt.Fprintf(&sb, "- **Estimated Tokens:** ~%d\n\n", res.EstimatedTkns)

	sb.WriteString("## Directory Structure\n\n```text\n")
	sb.WriteString(res.TreeASCII)
	sb.WriteString("```\n\n")

	sb.WriteString("## Files\n\n")
	for _, f := range res.Files {
		fmt.Fprintf(&sb, "### `%s`\n\n", f.Path)
		fence := "```"
		if strings.Contains(f.Content, "```") {
			fence = "````"
		}
		fmt.Fprintf(&sb, "%s%s\n", fence, f.Language)
		sb.WriteString(f.Content)
		if !strings.HasSuffix(f.Content, "\n") {
			sb.WriteString("\n")
		}
		fmt.Fprintf(&sb, "%s\n\n", fence)
	}

	return sb.String(), nil
}
