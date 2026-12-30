package contextpack

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AdemGhalleb/ContextKit/internal/benchdata"
	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/indexer"
	"github.com/AdemGhalleb/ContextKit/internal/retrieval"
	"github.com/AdemGhalleb/ContextKit/internal/tokenizer"
)

func TestRankingAndFormats(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "atlas")
	cfg := config.Default()
	idx, _, err := indexer.Build(context.Background(), root, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	hits, err := (retrieval.Ranker{Weights: cfg.Weights}).Rank(context.Background(), idx, "Authenticate session token")
	if err != nil || len(hits) == 0 || !strings.Contains(hits[0].Path, "auth") || len(hits[0].Reasons) == 0 {
		t.Fatalf("ranking: %+v %v", hits, err)
	}
	for _, format := range []string{"markdown", "json", "xml"} {
		for _, budget := range []int{256, 512, 2000} {
			p, err := Build(context.Background(), root, idx, cfg, Options{Task: "Authenticate session token", Format: format, Budget: budget})
			if err != nil {
				t.Fatalf("%s %d: %v", format, budget, err)
			}
			s, err := Render(p, format)
			if err != nil {
				t.Fatal(err)
			}
			if tokenizer.Estimate(s) > budget {
				t.Fatalf("%s exceeds budget: %d", format, tokenizer.Estimate(s))
			}
			if format == "json" && !json.Valid([]byte(s)) {
				t.Fatal("invalid JSON")
			}
			if format == "xml" {
				var v any
				if err := xml.Unmarshal([]byte(s), &v); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestExplicitAndTruncation(t *testing.T) {
	root := t.TempDir()
	source := "package x\n" + strings.Repeat("func LongFunction() {}\n", 300)
	if err := os.WriteFile(filepath.Join(root, "large.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	idx, _, err := indexer.Build(context.Background(), root, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Build(context.Background(), root, idx, cfg, Options{Files: []string{"large.go"}, Format: "markdown", Budget: 512})
	if err != nil || len(p.Files) != 1 || !p.Files[0].Excerpt {
		t.Fatalf("excerpt: %+v %v", p, err)
	}
	if _, err := Build(context.Background(), root, idx, cfg, Options{Files: []string{"missing"}, Format: "markdown", Budget: 512}); err == nil {
		t.Fatal("expected missing file error")
	}
}

func BenchmarkContext(b *testing.B) {
	root := filepath.Join("..", "..", "testdata", "atlas")
	cfg := config.Default()
	idx, _, err := indexer.Build(context.Background(), root, cfg, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Build(context.Background(), root, idx, cfg, Options{Task: "session authentication", Format: "markdown", Budget: 8000}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRank(b *testing.B) {
	root := filepath.Join("..", "..", "testdata", "atlas")
	cfg := config.Default()
	idx, _, err := indexer.Build(context.Background(), root, cfg, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := (retrieval.Ranker{Weights: cfg.Weights}).Rank(context.Background(), idx, "session authentication"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkContext1000(b *testing.B) {
	root := b.TempDir()
	if err := benchdata.Generate(root, 1000); err != nil {
		b.Fatal(err)
	}
	cfg := config.Default()
	idx, _, err := indexer.Build(context.Background(), root, cfg, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Build(context.Background(), root, idx, cfg, Options{Task: "connection session", Format: "markdown", Budget: 8000}); err != nil {
			b.Fatal(err)
		}
	}
}
