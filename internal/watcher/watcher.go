// Package watcher polls repository metadata and incrementally rebuilds indexes.
package watcher

import (
	"context"
	"time"

	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/indexer"
)

// Run invokes update after changes. Directory metadata is scanned on each tick,
// while unchanged files retain their parsed index entries.
func Run(ctx context.Context, root string, cfg config.Config, interval time.Duration, initial *indexer.Index, update func(*indexer.Index, indexer.Stats) error) error {
	if interval <= 0 {
		return context.DeadlineExceeded
	}
	previous := initial
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			idx, stats, err := indexer.Build(ctx, root, cfg, previous)
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
			if stats.Read > 0 || stats.Removed > 0 {
				if err := update(idx, stats); err != nil {
					return err
				}
				previous = idx
			}
		}
	}
}
