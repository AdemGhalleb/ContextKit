package indexer

import (
	"context"
	"testing"

	"github.com/AdemGhalleb/ContextKit/internal/benchdata"
	"github.com/AdemGhalleb/ContextKit/internal/config"
)

func BenchmarkIndex1000(b *testing.B) {
	root := b.TempDir()
	if err := benchdata.Generate(root, 1000); err != nil {
		b.Fatal(err)
	}
	cfg := config.Default()
	idx, _, err := Build(context.Background(), root, cfg, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("full", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, _, err := Build(context.Background(), root, cfg, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("incremental", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, _, err := Build(context.Background(), root, cfg, idx); err != nil {
				b.Fatal(err)
			}
		}
	})
}
