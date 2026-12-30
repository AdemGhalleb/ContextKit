// Package scanner discovers project files without following symbolic links.
package scanner

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/AdemGhalleb/ContextKit/internal/config"
)

type File struct {
	Path     string    `json:"path"`
	Language string    `json:"language"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"-"`
}

type Result struct {
	Files   []File
	Skipped int
}

var extensions = map[string]string{
	".go": "Go", ".rs": "Rust", ".py": "Python", ".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".ts": "TypeScript", ".tsx": "TypeScript", ".java": "Java", ".c": "C", ".h": "C/C++", ".cc": "C++", ".cpp": "C++", ".cxx": "C++", ".hpp": "C++",
	".cs": "C#", ".rb": "Ruby", ".php": "PHP", ".kt": "Kotlin", ".kts": "Kotlin", ".swift": "Swift",
	".json": "JSON", ".yaml": "YAML", ".yml": "YAML", ".toml": "TOML", ".xml": "XML", ".md": "Markdown", ".mdx": "Markdown", ".sql": "SQL", ".sh": "Shell",
}

func Language(name string) string {
	if l := extensions[strings.ToLower(filepath.Ext(name))]; l != "" {
		return l
	}
	switch strings.ToLower(filepath.Base(name)) {
	case ".editorconfig":
		return "EditorConfig"
	case "requirements.txt":
		return "Python requirements"
	case "build.gradle":
		return "Gradle"
	case "dockerfile":
		return "Dockerfile"
	case "makefile", "gnumakefile":
		return "Make"
	case "go.mod", "go.sum":
		return "Go module"
	case "gemfile", "rakefile":
		return "Ruby"
	}
	return ""
}

// Scan walks directories in lexical order. Exclusions are always applied before
// gitignore rules and cannot be negated by repository rules.
func Scan(ctx context.Context, root string, cfg config.Config) (Result, error) {
	var out Result
	excludes := make([]rule, 0, len(cfg.Exclude)+2)
	for _, p := range append([]string{".git", ".contextkit"}, cfg.Exclude...) {
		p = strings.Trim(p, "/")
		if p != "" {
			excludes = append(excludes, rule{pattern: p, anchored: strings.Contains(p, "/")})
		}
	}
	var walk func(string, []rule) error
	walk = func(rel string, inherited []rule) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		local, err := readRules(root, rel)
		if err != nil {
			return fmt.Errorf("read .gitignore in %s: %w", rel, err)
		}
		rules := append(append([]rule(nil), inherited...), local...)
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return fmt.Errorf("read directory %s: %w", rel, err)
		}
		for _, e := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			name := e.Name()
			p := name
			if rel != "" {
				p = rel + "/" + name
			}
			if e.Type()&fs.ModeSymlink != 0 || ignored(p, e.IsDir(), excludes) || ignored(p, e.IsDir(), rules) {
				out.Skipped++
				continue
			}
			if e.IsDir() {
				if err := walk(p, rules); err != nil {
					return err
				}
				continue
			}
			lang := Language(name)
			if lang == "" {
				continue
			}
			info, err := e.Info()
			if err != nil {
				return fmt.Errorf("stat %s: %w", p, err)
			}
			if !info.Mode().IsRegular() || info.Size() > cfg.MaxFileBytes {
				out.Skipped++
				continue
			}
			out.Files = append(out.Files, File{p, lang, info.Size(), info.ModTime()})
		}
		return nil
	}
	err := walk("", nil)
	sort.Slice(out.Files, func(i, j int) bool { return out.Files[i].Path < out.Files[j].Path })
	return out, err
}
