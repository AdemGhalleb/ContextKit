// Package retrieval ranks indexed files using local lexical and graph signals.
package retrieval

import (
	"context"
	"math"
	"path"
	"sort"
	"strings"

	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/indexer"
)

type Hit struct {
	Path    string   `json:"path"`
	Score   float64  `json:"score"`
	Reasons []string `json:"reasons"`
}

// Semantic can supply optional additional scores for indexed paths.
// Implementations must honor cancellation. A nil provider keeps ranking offline.
type Semantic interface {
	Scores(context.Context, string, []indexer.Document) (map[string]float64, error)
}

type Ranker struct {
	Weights  config.Weights
	Semantic Semantic
}

var stop = map[string]bool{"the": true, "and": true, "to": true, "of": true, "in": true, "for": true, "a": true, "an": true, "add": true, "fix": true, "with": true, "on": true, "is": true, "this": true, "from": true}

func Query(s string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range indexer.Tokens(s) {
		if !stop[t] && !seen[t] {
			out = append(out, t)
			seen[t] = true
		}
	}
	return out
}

func (r Ranker) Rank(ctx context.Context, idx *indexer.Index, task string) ([]Hit, error) {
	q := Query(task)
	docs := idx.Documents
	df := map[string]int{}
	lengths := make([]int, len(docs))
	total := 0
	for i, d := range docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for _, n := range d.Terms {
			lengths[i] += n
		}
		total += lengths[i]
		for _, t := range q {
			if d.Terms[t] > 0 {
				df[t]++
			}
		}
	}
	avg := float64(total) / math.Max(1, float64(len(docs)))
	if avg == 0 {
		avg = 1
	}
	hits := make([]Hit, len(docs))
	for i, d := range docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		h := Hit{Path: d.Path}
		var lex, sym, pathScore float64
		pt := indexer.Terms(d.Path)
		st := map[string]int{}
		for _, s := range d.Symbols {
			for _, t := range indexer.Tokens(s.Name) {
				st[t]++
			}
		}
		for _, t := range q {
			tf := float64(d.Terms[t])
			if tf > 0 {
				idf := math.Log(1 + (float64(len(docs)-df[t])+0.5)/(float64(df[t])+0.5))
				lex += idf * tf * 2.2 / (tf + 1.2*(0.25+0.75*float64(lengths[i])/avg))
			}
			if st[t] > 0 {
				sym++
			}
			if pt[t] > 0 {
				pathScore++
			}
		}
		if lex > 0 {
			h.Reasons = append(h.Reasons, "content terms")
			h.Score += lex * r.Weights.Lexical
		}
		if sym > 0 {
			h.Reasons = append(h.Reasons, "symbol match")
			h.Score += sym * r.Weights.Symbols
		}
		if pathScore > 0 {
			h.Reasons = append(h.Reasons, "path match")
			h.Score += pathScore * r.Weights.Path
		}
		if len(q) == 0 {
			h.Score = 1
			if indexer.IsTest(d.Path) {
				h.Score = 0.7
			}
			if strings.HasSuffix(strings.ToLower(d.Path), "main.go") || strings.EqualFold(d.Path, "README.md") {
				h.Score = 3
				h.Reasons = append(h.Reasons, "project entry")
			}
			if len(h.Reasons) == 0 {
				h.Reasons = append(h.Reasons, "repository overview")
			}
		}
		hits[i] = h
	}
	base := map[string]float64{}
	for _, h := range hits {
		base[h.Path] = h.Score
	}
	frameworkQuery := map[string]bool{}
	for _, f := range idx.Overview.Frameworks {
		for _, t := range q {
			if t == f {
				frameworkQuery[f] = true
			}
		}
	}
	for i, d := range docs {
		matched := false
		for _, imp := range d.Imports {
			for _, t := range indexer.Tokens(imp) {
				if frameworkQuery[t] {
					matched = true
				}
			}
		}
		if matched && r.Weights.Related > 0 {
			hits[i].Score += r.Weights.Related
			hits[i].Reasons = append(hits[i].Reasons, "framework import")
		}
	}
	matchedStems := map[string]bool{}
	matchedDirs := map[string]bool{}
	for _, d := range docs {
		if base[d.Path] <= 0 {
			continue
		}
		if !indexer.IsTest(d.Path) {
			matchedStems[stem(d.Path)] = true
		}
		dir := path.Dir(d.Path)
		for {
			matchedDirs[dir] = true
			if dir == "." {
				break
			}
			dir = path.Dir(dir)
		}
	}
	for i, d := range docs {
		if len(q) == 0 {
			break
		}
		if indexer.IsTest(d.Path) && matchedStems[stem(d.Path)] && r.Weights.Related > 0 {
			hits[i].Score += r.Weights.Related
			hits[i].Reasons = append(hits[i].Reasons, "related test")
		}
		name := strings.ToLower(path.Base(d.Path))
		if (name == "agents.md" || name == "contributing.md" || name == ".editorconfig") && matchedDirs[path.Dir(d.Path)] && r.Weights.Related > 0 {
			hits[i].Score += r.Weights.Related
			hits[i].Reasons = append(hits[i].Reasons, "project conventions")
		}
	}
	incoming := map[string]bool{}
	for _, d := range docs {
		if base[d.Path] > 0 {
			for _, p := range d.Links {
				incoming[p] = true
			}
		}
	}
	for i, d := range docs {
		related := incoming[d.Path]
		for _, p := range d.Links {
			if base[p] > 0 {
				related = true
			}
		}
		if related && len(q) > 0 && r.Weights.Related > 0 {
			hits[i].Score += r.Weights.Related
			hits[i].Reasons = append(hits[i].Reasons, "import relationship")
		}
	}
	if r.Semantic != nil {
		scores, err := r.Semantic.Scores(ctx, task, docs)
		if err != nil {
			return nil, err
		}
		for i := range hits {
			if s := scores[hits[i].Path]; s > 0 && !math.IsInf(s, 0) && !math.IsNaN(s) {
				hits[i].Score += s
				hits[i].Reasons = append(hits[i].Reasons, "semantic score")
			}
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].Path < hits[j].Path
		}
		return hits[i].Score > hits[j].Score
	})
	return hits, nil
}

func stem(p string) string {
	b := strings.ToLower(path.Base(p))
	b = strings.TrimSuffix(b, path.Ext(b))
	b = strings.TrimPrefix(b, "test_")
	b = strings.TrimSuffix(b, "_test")
	b = strings.TrimSuffix(b, "_spec")
	b = strings.TrimSuffix(b, ".test")
	b = strings.TrimSuffix(b, ".spec")
	b = strings.TrimSuffix(b, "test")
	return b
}
