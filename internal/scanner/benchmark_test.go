package scanner

import (
	"context"
	"path/filepath"
	"testing"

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
