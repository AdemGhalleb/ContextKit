package retrieval

import (
	"context"
	"errors"
	"testing"

	"github.com/AdemGhalleb/ContextKit/internal/config"
	"github.com/AdemGhalleb/ContextKit/internal/indexer"
	"github.com/AdemGhalleb/ContextKit/internal/scanner"
)

func TestRankDeterministicAndCanceled(t *testing.T) {
	idx := &indexer.Index{Documents: []indexer.Document{
		{File: scanner.File{Path: "auth.py"}, Terms: map[string]int{"authenticate": 2}},
		{File: scanner.File{Path: "other.py"}, Terms: map[string]int{"other": 1}},
		{File: scanner.File{Path: "test_auth.py"}, Terms: map[string]int{"test": 1}},
	}}
	r := Ranker{Weights: config.Default().Weights}
	hits, err := r.Rank(context.Background(), idx, "authenticate")
	if err != nil || hits[0].Path != "auth.py" || hits[1].Path != "test_auth.py" {
		t.Fatalf("hits: %+v %v", hits, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Rank(ctx, idx, "authenticate"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}
