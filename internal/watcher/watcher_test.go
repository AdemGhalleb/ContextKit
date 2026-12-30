package watcher

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/indexer"
)

func TestWatchUpdatesAndCancels(t *testing.T) {
	root := t.TempDir()
	cfg := config.Default()
	idx, _, err := indexer.Build(context.Background(), root, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "worker.py"), []byte("def run(): pass\n"), 0644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	called := false
	err = Run(ctx, root, cfg, 10*time.Millisecond, idx, func(next *indexer.Index, stats indexer.Stats) error {
		called = true
		if stats.Read != 1 || len(next.Documents) != 1 {
			t.Errorf("unexpected update: %+v", stats)
		}
		cancel()
		return nil
	})
	if err != nil || !called {
		t.Fatalf("watch: %v called=%v", err, called)
	}
}
