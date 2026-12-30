// Package integrations writes assistant instruction files and generic exports.
package integrations

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/AdemGhalleb/ContextKit/internal/indexer"
)

// Artifact returns the relative path and content for a supported integration.
func Artifact(tool string, idx *indexer.Index, export string) (string, string, error) {
	var langs []string
	for l := range idx.Overview.Languages {
		langs = append(langs, l)
	}
	sort.Strings(langs)
	body := "# Project context\n\nLanguages: " + strings.Join(langs, ", ") + ".\n"
	if len(idx.Overview.Frameworks) > 0 {
		body += "Framework signals: " + strings.Join(idx.Overview.Frameworks, ", ") + ".\n"
	}
	body += "\nUse `contextkit context --task \"describe the change\"` to obtain relevant local files before making changes.\n"
	switch tool {
	case "claude":
		return "CLAUDE.md", body, nil
	case "cursor":
		return ".cursor/rules/contextkit.mdc", "---\ndescription: ContextKit repository guidance\nalwaysApply: true\n---\n\n" + body, nil
	case "copilot":
		return ".github/copilot-instructions.md", body, nil
	case "openai", "generic":
		return ".contextkit/context.md", export, nil
	default:
		return "", "", fmt.Errorf("unknown integration %q (use claude, cursor, copilot, openai or generic)", tool)
	}
}

// Write refuses to replace existing files unless force is explicitly set.
func Write(root, rel, content string, force bool) error {
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		return err
	}
	flag := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if force {
		flag = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	f, err := os.OpenFile(full, flag, 0644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
