// Package indexer builds and persists a reusable repository index.
package indexer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"unicode/utf8"

	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/parser"
	"github.com/AdemGhalleb/ContextKit/internal/scanner"
)

const Schema = 1

type Document struct {
	scanner.File
	Symbols    []parser.Symbol `json:"symbols,omitempty"`
	Imports    []string        `json:"imports,omitempty"`
	Links      []string        `json:"links,omitempty"`
	Terms      map[string]int  `json:"terms,omitempty"`
	Diagnostic string          `json:"diagnostic,omitempty"`
	Stamp      int64           `json:"modified_ns"`
}

type Index struct {
	Schema       int        `json:"schema"`
	MaxFileBytes int64      `json:"max_file_bytes"`
	Documents    []Document `json:"documents"`
	Overview     Overview   `json:"overview"`
}

type Overview struct {
	Languages   map[string]int `json:"languages"`
	Frameworks  []string       `json:"frameworks"`
	Packages    []string       `json:"packages"`
	EntryPoints []string       `json:"entry_points"`
	ConfigFiles []string       `json:"config_files"`
	Tests       []string       `json:"tests"`
	Docs        []string       `json:"docs"`
	Manifests   []Manifest     `json:"manifests"`
	Layout      []string       `json:"layout"`
	Conventions []string       `json:"conventions"`
}

type Stats struct{ Read, Reused, Removed, Skipped int }

func ReadFile(root string, f scanner.File, limit int64) ([]byte, error) {
	full := filepath.Join(root, filepath.FromSlash(f.Path))
	info, err := os.Lstat(full)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", f.Path)
	}
	h, err := os.Open(full)
	if err != nil {
		return nil, err
	}
	defer h.Close()
	data, err := io.ReadAll(io.LimitReader(h, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s exceeds file size limit", f.Path)
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return nil, ErrBinary
	}
	return data, nil
}

var ErrBinary = fmt.Errorf("binary file")

// Build reuses documents whose size and modification time have not changed.
// Pass nil to force a full rebuild.
func Build(ctx context.Context, root string, cfg config.Config, previous *Index) (*Index, Stats, error) {
	scan, err := scanner.Scan(ctx, root, cfg)
	if err != nil {
		return nil, Stats{}, err
	}
	stats := Stats{Skipped: scan.Skipped}
	old := map[string]Document{}
	if previous != nil && previous.Schema == Schema && previous.MaxFileBytes == cfg.MaxFileBytes {
		for _, d := range previous.Documents {
			old[d.Path] = d
		}
	}
	type job struct {
		i    int
		file scanner.File
	}
	type result struct {
		i   int
		doc Document
		err error
	}
	docs := make([]Document, len(scan.Files))
	var pending []job
	changedExisting := map[int]bool{}
	for i, f := range scan.Files {
		if d, ok := old[f.Path]; ok {
			delete(old, f.Path)
			if d.Size == f.Size && d.Stamp == f.Modified.UnixNano() && d.Language == f.Language {
				d.File = f
				docs[i] = d
				stats.Reused++
				continue
			}
			changedExisting[i] = true
		}
		pending = append(pending, job{i, f})
	}
	stats.Removed = len(old)
	jobs := make(chan job)
	results := make(chan result)
	var wg sync.WaitGroup
	for n := 0; n < cfg.Workers; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if err := ctx.Err(); err != nil {
					results <- result{i: j.i, err: err}
					continue
				}
				data, err := ReadFile(root, j.file, cfg.MaxFileBytes)
				if err != nil {
					results <- result{i: j.i, err: err}
					continue
				}
				parsed := parser.Extract(j.file.Language, data)
				d := Document{File: j.file, Symbols: parsed.Symbols, Imports: parsed.Imports, Diagnostic: parsed.Diagnostic, Terms: Terms(string(data)), Stamp: j.file.Modified.UnixNano()}
				results <- result{i: j.i, doc: d}
			}
		}()
	}
	go func() {
		for _, j := range pending {
			jobs <- j
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()
	var firstErr error
	for r := range results {
		if r.err == ErrBinary {
			stats.Skipped++
			if changedExisting[r.i] {
				stats.Removed++
			}
			continue
		}
		if r.err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("index %s: %w", scan.Files[r.i].Path, r.err)
			}
			continue
		}
		docs[r.i] = r.doc
		stats.Read++
	}
	if firstErr != nil {
		return nil, stats, firstErr
	}
	compact := docs[:0]
	for _, d := range docs {
		if d.Path != "" {
			compact = append(compact, d)
		}
	}
	idx := &Index{Schema: Schema, MaxFileBytes: cfg.MaxFileBytes, Documents: compact}
	idx.Overview, err = summarize(root, idx.Documents, cfg)
	if err != nil {
		return nil, stats, fmt.Errorf("summarize repository: %w", err)
	}
	connect(idx.Overview.Manifests, idx.Documents)
	return idx, stats, ctx.Err()
}

func CachePath(root string) string { return filepath.Join(root, ".contextkit", "index.json") }

func Load(root string) (*Index, error) {
	b, err := os.ReadFile(CachePath(root))
	if err != nil {
		return nil, err
	}
	var idx Index
	if err := json.Unmarshal(b, &idx); err != nil {
		return nil, fmt.Errorf("decode index: %w", err)
	}
	if idx.Schema != Schema {
		return nil, fmt.Errorf("unsupported index schema %d", idx.Schema)
	}
	return &idx, nil
}

func Save(root string, idx *Index) error {
	dir := filepath.Dir(CachePath(root))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "index-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err := json.NewEncoder(f).Encode(idx); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(name, CachePath(root))
}

// SortDocuments ensures stable ordering for consumers constructing indexes.
func SortDocuments(d []Document) { sort.Slice(d, func(i, j int) bool { return d[i].Path < d[j].Path }) }
