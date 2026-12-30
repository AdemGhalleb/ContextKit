// Package cli implements the ContextKit command line interface.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/contextpack"
	"github.com/AdemGhalleb/ContextKit/internal/indexer"
	"github.com/AdemGhalleb/ContextKit/internal/integrations"
	"github.com/AdemGhalleb/ContextKit/internal/tokenizer"
	"github.com/AdemGhalleb/ContextKit/internal/watcher"
)

// Version can be set at build time with -ldflags.
var Version = "1.0.0"

const Help = `ContextKit — local repository context for coding assistants

Usage: contextkit <command> [options]

Commands:
  init       Write a default configuration
  analyze    Summarize the repository
  map        List indexed files and local imports
  context    Generate a context package
  integrate  Write assistant integration artifacts
  watch      Update the index and context when files change
  doctor     Show configuration and index diagnostics
  version    Print the version

Run contextkit <command> --help for command options.
`

type options struct {
	root, format, task, files, output, tool string
	budget                                  int
	rebuild, force                          bool
	interval                                time.Duration
}

func flags(command string, stderr io.Writer) (*flag.FlagSet, *options) {
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	f.SetOutput(stderr)
	o := &options{}
	f.StringVar(&o.root, "root", ".", "repository directory")
	switch command {
	case "analyze", "map", "context", "integrate", "watch", "doctor":
		f.BoolVar(&o.rebuild, "rebuild", false, "discard the cached index and rebuild")
	}
	switch command {
	case "analyze", "map":
		f.StringVar(&o.format, "format", "markdown", "output format: markdown or json")
	case "context":
		f.StringVar(&o.format, "format", "markdown", "output format: markdown, xml or json")
	}
	switch command {
	case "context", "watch":
		f.StringVar(&o.task, "task", "", "task description for ranking")
		f.StringVar(&o.files, "files", "", "comma-separated repository-relative paths or glob patterns")
		f.IntVar(&o.budget, "budget", 0, "estimated token budget (default from configuration)")
	}
	switch command {
	case "context", "watch":
		f.StringVar(&o.output, "output", "", "write output to a file instead of stdout")
	}
	if command == "integrate" {
		f.StringVar(&o.tool, "tool", "", "claude, cursor, copilot, openai or generic")
		f.BoolVar(&o.force, "force", false, "replace an existing integration file")
	}
	if command == "watch" {
		f.DurationVar(&o.interval, "interval", 2*time.Second, "metadata polling interval")
	}
	return f, o
}

// Run executes a command and returns its process exit status.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(stdout, Help)
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Fprintln(stdout, Version)
		return 0
	}
	command := args[0]
	switch command {
	case "init", "analyze", "map", "context", "integrate", "watch", "doctor":
	default:
		fmt.Fprintf(stderr, "unknown command %q; run contextkit --help\n", command)
		return 2
	}
	f, o := flags(command, stderr)
	if err := f.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected positional arguments")
		return 2
	}
	if err := execute(ctx, command, *o, stdout, stderr); err != nil {
		fmt.Fprintf(stderr, "contextkit: %v\n", err)
		return 1
	}
	return 0
}

func execute(ctx context.Context, command string, o options, stdout, stderr io.Writer) error {
	root, err := filepath.Abs(o.root)
	if err != nil {
		return err
	}
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("root is not a directory")
	}
	if command == "init" {
		if err := config.Init(root); err != nil {
			return fmt.Errorf("create configuration: %w", err)
		}
		_, err = fmt.Fprintln(stdout, "Created "+config.Filename)
		return err
	}
	cfg, err := config.Load(root)
	if err != nil {
		return err
	}
	if o.budget == 0 {
		o.budget = cfg.Budget
	}
	if o.budget < 256 || o.budget > 10000000 {
		return fmt.Errorf("budget must be between 256 and 10000000")
	}
	var previous *indexer.Index
	if !o.rebuild {
		previous, err = indexer.Load(root)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("load index (use --rebuild to replace): %w", err)
		}
	}
	start := time.Now()
	if terminal(stderr) {
		fmt.Fprintln(stderr, "ContextKit · analyzing repository…")
	}
	idx, stats, err := indexer.Build(ctx, root, cfg, previous)
	if err != nil {
		return err
	}
	if terminal(stderr) && time.Since(start) > 500*time.Millisecond {
		fmt.Fprintf(stderr, "ContextKit · %d files indexed in %s (%d reused)\n", len(idx.Documents), time.Since(start).Round(time.Millisecond), stats.Reused)
	}
	if err := indexer.Save(root, idx); err != nil {
		return fmt.Errorf("save index: %w", err)
	}
	switch command {
	case "analyze":
		if o.format == "json" {
			return writeJSON(stdout, idx.Overview)
		}
		if o.format != "markdown" {
			return fmt.Errorf("format must be markdown or json")
		}
		return writeText(stdout, decorate(stdout, describe(idx)))
	case "map":
		if o.format == "json" {
			type entry struct {
				Path     string   `json:"path"`
				Language string   `json:"language"`
				Links    []string `json:"links"`
			}
			entries := make([]entry, 0, len(idx.Documents))
			for _, d := range idx.Documents {
				entries = append(entries, entry{d.Path, d.Language, d.Links})
			}
			return writeJSON(stdout, entries)
		}
		if o.format != "markdown" {
			return fmt.Errorf("format must be markdown or json")
		}
		var b strings.Builder
		b.WriteString("# Repository map\n\n")
		for _, d := range idx.Documents {
			fmt.Fprintf(&b, "- %s (%s)", d.Path, d.Language)
			if len(d.Links) > 0 {
				fmt.Fprintf(&b, " → %s", strings.Join(d.Links, ", "))
			}
			b.WriteByte('\n')
		}
		return writeText(stdout, b.String())
	case "doctor":
		diagnostics := 0
		for _, d := range idx.Documents {
			if d.Diagnostic != "" {
				diagnostics++
				fmt.Fprintf(stderr, "%s: %s\n", d.Path, d.Diagnostic)
			}
		}
		for _, m := range idx.Overview.Manifests {
			if m.Diagnostic != "" {
				diagnostics++
				fmt.Fprintf(stderr, "%s: %s\n", m.Path, m.Diagnostic)
			}
		}
		_, err = fmt.Fprintf(stdout, "Root: %s\nIndexed: %d\nRead: %d  Reused: %d  Removed: %d  Skipped: %d\nParse diagnostics: %d\n", root, len(idx.Documents), stats.Read, stats.Reused, stats.Removed, stats.Skipped, diagnostics)
		return err
	case "integrate":
		export := ""
		if o.tool == "openai" || o.tool == "generic" {
			p, err := contextpack.Build(ctx, root, idx, cfg, contextpack.Options{Format: "markdown", Budget: o.budget})
			if err != nil {
				return err
			}
			export, err = contextpack.Render(p, "markdown")
			if err != nil {
				return err
			}
		}
		rel, body, err := integrations.Artifact(o.tool, idx, export)
		if err != nil {
			return err
		}
		if err = integrations.Write(root, rel, body, o.force); err != nil {
			return fmt.Errorf("write %s: %w", rel, err)
		}
		_, err = fmt.Fprintln(stdout, "Wrote "+rel)
		return err
	case "context", "watch":
		format := o.format
		if format == "" {
			format = "markdown"
		}
		var files []string
		if o.files != "" {
			for _, s := range strings.Split(o.files, ",") {
				if s = strings.TrimSpace(s); s != "" {
					files = append(files, s)
				}
			}
		}
		generate := func(current *indexer.Index) (string, error) {
			p, err := contextpack.Build(ctx, root, current, cfg, contextpack.Options{Task: o.task, Files: files, Format: format, Budget: o.budget})
			if err != nil {
				return "", err
			}
			return contextpack.Render(p, format)
		}
		if command == "context" {
			s, err := generate(idx)
			if err != nil {
				return err
			}
			if o.output != "" {
				return writeOutput(o.output, s)
			}
			return writeText(stdout, s)
		}
		if o.interval <= 0 {
			return fmt.Errorf("interval must be positive")
		}
		output := o.output
		if output == "" {
			output = filepath.Join(root, ".contextkit", "context.md")
		}
		update := func(current *indexer.Index, stats indexer.Stats) error {
			s, err := generate(current)
			if err != nil {
				return err
			}
			if err = writeOutput(output, s); err != nil {
				return err
			}
			if err = indexer.Save(root, current); err != nil {
				return err
			}
			_, err = fmt.Fprintf(stderr, "Updated %s (read %d, reused %d, removed %d; ~%d tokens)\n", output, stats.Read, stats.Reused, stats.Removed, tokenizer.Estimate(s))
			return err
		}
		if err := update(idx, stats); err != nil {
			return err
		}
		return watcher.Run(ctx, root, cfg, o.interval, idx, update)
	}
	return nil
}

func terminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func decorate(w io.Writer, s string) string {
	if !terminal(w) || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return s
	}
	head, rest, ok := strings.Cut(s, "\n")
	if !ok {
		return s
	}
	return "\x1b[1;36m" + head + "\x1b[0m\n" + rest
}

func writeOutput(name, s string) error {
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}
	return os.WriteFile(name, []byte(s), 0644)
}
func writeText(w io.Writer, s string) error { _, err := io.WriteString(w, s); return err }
func writeJSON(w io.Writer, v any) error {
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(v)
}
func describe(idx *indexer.Index) string {
	var b strings.Builder
	b.WriteString("# Repository overview\n\n")
	var langs []string
	for l, n := range idx.Overview.Languages {
		langs = append(langs, fmt.Sprintf("%s (%d)", l, n))
	}
	sort.Strings(langs)
	fmt.Fprintf(&b, "Files: %d\n\nLanguages: %s\n", len(idx.Documents), strings.Join(langs, ", "))
	for _, s := range []struct {
		title  string
		values []string
	}{
		{"Framework signals", idx.Overview.Frameworks}, {"Top-level directories", idx.Overview.Layout}, {"Convention files", idx.Overview.Conventions}, {"Package manifests", idx.Overview.Packages}, {"Entry points", idx.Overview.EntryPoints}, {"Configuration", idx.Overview.ConfigFiles}, {"Tests", idx.Overview.Tests}, {"Documentation", idx.Overview.Docs},
	} {
		if len(s.values) > 0 {
			fmt.Fprintf(&b, "\n## %s\n\n", s.title)
			for _, v := range s.values {
				fmt.Fprintf(&b, "- %s\n", v)
			}
		}
	}
	return b.String()
}
