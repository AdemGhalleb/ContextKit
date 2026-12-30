package retrieval

import (
	"context"
	"testing"

	"github.com/AdemGhalleb/ContextKit/internal/benchdata"
	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/indexer"
)

func BenchmarkRank1000(b *testing.B) {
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
		if _, err := (Ranker{Weights: cfg.Weights}).Rank(context.Background(), idx, "connection session"); err != nil {
			b.Fatal(err)
		}
	}
}
