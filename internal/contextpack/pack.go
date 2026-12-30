// Package contextpack selects and renders bounded context packages.
package contextpack

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/indexer"
	"github.com/AdemGhalleb/ContextKit/internal/parser"
	"github.com/AdemGhalleb/ContextKit/internal/retrieval"
	"github.com/AdemGhalleb/ContextKit/internal/tokenizer"
)

type File struct {
	Path     string          `json:"path" xml:"path"`
	Language string          `json:"language" xml:"language"`
	Reasons  []string        `json:"reasons" xml:"reasons>reason"`
	Symbols  []parser.Symbol `json:"symbols,omitempty" xml:"symbols>symbol"`
	Imports  []string        `json:"imports,omitempty" xml:"imports>name"`
	Links    []string        `json:"links,omitempty" xml:"links>path"`
	Content  string          `json:"content" xml:"content"`
	Excerpt  bool            `json:"excerpt,omitempty" xml:"excerpt,omitempty"`
}

type Pack struct {
	XMLName       xml.Name `json:"-" xml:"contextkit"`
	Task          string   `json:"task,omitempty" xml:"task,omitempty"`
	Overview      string   `json:"overview" xml:"overview"`
	Files         []File   `json:"files" xml:"files>file"`
	Excluded      []string `json:"excluded,omitempty" xml:"excluded>file"`
	ExcludedCount int      `json:"excluded_count" xml:"excluded_count"`
}

type Options struct {
	Task, Format string
	Files        []string
	Budget       int
}

func Render(p Pack, format string) (string, error) {
	switch format {
	case "json":
		b, err := json.MarshalIndent(p, "", "  ")
		return string(b) + "\n", err
	case "xml":
		b, err := xml.MarshalIndent(p, "", "  ")
		return xml.Header + string(b) + "\n", err
	case "markdown":
		var b strings.Builder
		b.WriteString("# ContextKit context\n\n")
		if p.Task != "" {
			fmt.Fprintf(&b, "Task: %s\n\n", p.Task)
		}
		fmt.Fprintf(&b, "## Project\n\n%s\n\n", p.Overview)
		for _, f := range p.Files {
			fmt.Fprintf(&b, "## %s\n\n%s · %s\n", f.Path, f.Language, strings.Join(f.Reasons, ", "))
			if len(f.Symbols) > 0 {
				var names []string
				for _, s := range f.Symbols {
					names = append(names, fmt.Sprintf("%s (L%d)", s.Name, s.Line))
				}
				fmt.Fprintf(&b, "\nSymbols: %s\n", strings.Join(names, ", "))
			}
			if len(f.Imports) > 0 {
				fmt.Fprintf(&b, "\nDeclared imports: %s\n", strings.Join(f.Imports, ", "))
			}
			if len(f.Links) > 0 {
				fmt.Fprintf(&b, "\nLocal links: %s\n", strings.Join(f.Links, ", "))
			}
			fence := "```"
			for strings.Contains(f.Content, fence) {
				fence += "`"
			}
			fmt.Fprintf(&b, "\n%s\n%s\n%s\n\n", fence, strings.TrimRight(f.Content, "\n"), fence)
		}
		if p.ExcludedCount > 0 {
			fmt.Fprintf(&b, "## Omitted\n\n%d files omitted", p.ExcludedCount)
			if len(p.Excluded) > 0 {
				fmt.Fprintf(&b, " (examples: %s)", strings.Join(p.Excluded, ", "))
			}
			b.WriteString(".\n")
		}
		return b.String(), nil
	default:
		return "", fmt.Errorf("unsupported format %q (use markdown, xml or json)", format)
	}
}

func overview(o indexer.Overview) string {
	var langs []string
	for k, n := range o.Languages {
		langs = append(langs, fmt.Sprintf("%s (%d)", k, n))
	}
	sort.Strings(langs)
	s := "Languages: " + strings.Join(langs, ", ") + "."
	if len(o.Frameworks) > 0 {
		s += " Framework signals: " + strings.Join(o.Frameworks, ", ") + "."
	}
	if len(o.Packages) > 0 {
		s += " Manifests: " + strings.Join(first(o.Packages, 5), ", ") + "."
	}
	if len(o.EntryPoints) > 0 {
		s += " Entry points: " + strings.Join(first(o.EntryPoints, 5), ", ") + "."
	}
	if len(o.Layout) > 0 {
		s += " Top-level directories: " + strings.Join(first(o.Layout, 10), ", ") + "."
	}
	if len(o.Conventions) > 0 {
		s += " Convention files: " + strings.Join(first(o.Conventions, 5), ", ") + "."
	}
	if len(o.Manifests) > 0 {
		m := o.Manifests[0]
		s += " Package manager: " + m.Manager + "."
		if len(m.Dependencies) > 0 {
			s += " Declared dependencies: " + strings.Join(first(m.Dependencies, 8), ", ") + "."
		}
	}
	return s
}

func first[T any](s []T, n int) []T {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func matches(p string, paths []string) bool {
	for _, s := range paths {
		s = strings.Trim(strings.ReplaceAll(s, "\\", "/"), "/")
		if p == s || strings.HasPrefix(p, s+"/") {
			return true
		}
		if ok, _ := path.Match(s, p); ok {
			return true
		}
	}
	return false
}

// Build prioritizes ranked files, then selects line excerpts when a whole file
// does not fit. The budget applies to the rendered representation.
func Build(ctx context.Context, root string, idx *indexer.Index, cfg config.Config, opt Options) (Pack, error) {
	p := Pack{Task: opt.Task, Overview: overview(idx.Overview)}
	if opt.Budget < 256 || opt.Budget > 10000000 {
		return p, fmt.Errorf("budget must be between 256 and 10000000")
	}
	initial, err := Render(p, opt.Format)
	if err != nil {
		return p, err
	}
	hits, err := (retrieval.Ranker{Weights: cfg.Weights}).Rank(ctx, idx, opt.Task)
	if err != nil {
		return p, err
	}
	docs := map[string]indexer.Document{}
	for _, d := range idx.Documents {
		docs[d.Path] = d
	}
	for _, requested := range opt.Files {
		found := false
		for _, d := range idx.Documents {
			if matches(d.Path, []string{requested}) {
				found = true
				break
			}
		}
		if !found {
			return p, fmt.Errorf("no indexed files match %q", requested)
		}
	}
	seen := map[[32]byte]bool{}
	omitted := map[string]string{}
	fits := func(candidate Pack) (bool, error) {
		s, err := Render(candidate, opt.Format)
		return tokenizer.Estimate(s) <= opt.Budget, err
	}
	empty, err := Render(Pack{}, opt.Format)
	if err != nil {
		return p, err
	}
	// Measure one file at a time to avoid repeatedly serializing the entire
	// growing package. The final render below enforces the exact estimate.
	cost := func(f File) (int, error) {
		s, err := Render(Pack{Files: []File{f}}, opt.Format)
		return len(s) - len(empty), err
	}
	used := len(initial)
	limit := opt.Budget*3 - 192
	for _, h := range hits {
		if err := ctx.Err(); err != nil {
			return p, err
		}
		d := docs[h.Path]
		if len(opt.Files) > 0 && !matches(d.Path, opt.Files) {
			continue
		}
		if len(opt.Files) == 0 && opt.Task != "" && h.Score <= 0 {
			omitted[d.Path] = "no task match"
			continue
		}
		if limit-used < 100 {
			omitted[d.Path] = "budget"
			continue
		}
		data, err := indexer.ReadFile(root, d.File, cfg.MaxFileBytes)
		if err != nil {
			return p, fmt.Errorf("read %s: %w", d.Path, err)
		}
		digest := sha256.Sum256(data)
		if seen[digest] {
			omitted[d.Path] = "duplicate content"
			continue
		}
		f := File{Path: d.Path, Language: d.Language, Reasons: h.Reasons, Symbols: relevantSymbols(d.Symbols, opt.Task), Imports: first(d.Imports, 12), Links: first(d.Links, 8), Content: string(data)}
		if len(opt.Files) > 0 {
			f.Reasons = append(f.Reasons, "explicit selection")
		}
		n, err := cost(f)
		if err != nil {
			return p, err
		}
		ok := used+n <= limit
		if !ok {
			lines := strings.Split(string(data), "\n")
			center := bestLine(lines, d.Symbols, opt.Task)
			f.Excerpt = true
			for size := min(len(lines), 80); size >= 4; size /= 2 {
				start := max(0, center-size/3)
				end := min(len(lines), start+size)
				f.Content = fmt.Sprintf("[lines %d–%d of %d]\n%s", start+1, end, len(lines), strings.Join(lines[start:end], "\n"))
				n, err = cost(f)
				if err != nil {
					return p, err
				}
				ok = used+n <= limit
				if ok {
					break
				}
			}
		}
		if ok {
			p.Files = append(p.Files, f)
			used += n
			seen[digest] = true
		} else {
			omitted[d.Path] = "budget"
		}
	}
	selected := map[string]bool{}
	for _, f := range p.Files {
		selected[f.Path] = true
	}
	for _, h := range hits {
		if selected[h.Path] || (len(opt.Files) > 0 && !matches(h.Path, opt.Files)) {
			continue
		}
		p.ExcludedCount++
		if len(p.Excluded) < 5 {
			reason := omitted[h.Path]
			if reason == "" {
				reason = "budget"
			}
			p.Excluded = append(p.Excluded, h.Path+" ("+reason+")")
		}
	}
	// Reserve space for the omission summary and shrink if serialization grows.
	for {
		ok, err := fits(p)
		if err != nil {
			return p, err
		}
		if ok {
			break
		}
		if len(p.Excluded) > 0 {
			p.Excluded = p.Excluded[:len(p.Excluded)-1]
			continue
		}
		if len(p.Files) > 0 {
			p.ExcludedCount++
			p.Files = p.Files[:len(p.Files)-1]
			continue
		}
		if len(p.Overview) > 40 {
			p.Overview = "Repository overview omitted to fit budget."
			continue
		}
		return p, fmt.Errorf("budget too small for context metadata")
	}
	return p, nil
}

func relevantSymbols(symbols []parser.Symbol, task string) []parser.Symbol {
	q := retrieval.Query(task)
	out := append([]parser.Symbol(nil), symbols...)
	if len(q) > 0 {
		score := func(s parser.Symbol) int {
			n := 0
			for _, t := range q {
				if strings.Contains(strings.ToLower(s.Name), t) {
					n++
				}
			}
			return n
		}
		sort.SliceStable(out, func(i, j int) bool { return score(out[i]) > score(out[j]) })
	}
	return first(out, 12)
}

func bestLine(lines []string, symbols []parser.Symbol, task string) int {
	q := retrieval.Query(task)
	best, score := 0, -1
	symbolLines := map[int]bool{}
	for _, s := range symbols {
		symbolLines[s.Line] = true
	}
	for i, line := range lines {
		lower := strings.ToLower(line)
		n := 0
		for _, t := range q {
			if strings.Contains(lower, t) {
				n += 2
			}
		}
		if symbolLines[i+1] {
			n++
		}
		if n > score {
			best, score = i, n
		}
	}
	return best
}
