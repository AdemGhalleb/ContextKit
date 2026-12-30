package scanner

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/AdemGhalleb/ContextKit/internal/benchdata"
	"github.com/AdemGhalleb/ContextKit/internal/config"
)

func BenchmarkScan(b *testing.B) {
	root := filepath.Join("..", "..", "testdata", "atlas")
	cfg := config.Default()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Scan(context.Background(), root, cfg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkScanScale(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprintf("files_%d", n), func(b *testing.B) {
			root := b.TempDir()
			if err := benchdata.Generate(root, n); err != nil {
				b.Fatal(err)
			}
			cfg := config.Default()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := Scan(context.Background(), root, cfg); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
