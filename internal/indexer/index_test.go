package indexer

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/AdemGhalleb/ContextKit/internal/config"
)

func fixture(t testing.TB) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../../testdata/atlas")); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestBuildIncrementalAndGraph(t *testing.T) {
	root := fixture(t)
	cfg := config.Default()
	idx, stats, err := Build(context.Background(), root, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Read == 0 || !slices.Contains(idx.Overview.Frameworks, "gin") || !slices.Contains(idx.Overview.Frameworks, "react") || !slices.Contains(idx.Overview.Frameworks, "fastapi") {
		t.Fatalf("overview: %+v stats %+v", idx.Overview, stats)
	}
	if len(idx.Overview.Packages) != 3 {
		t.Fatalf("packages: %v", idx.Overview.Packages)
	}
	links := map[string][]string{}
	for _, d := range idx.Documents {
		links[d.Path] = d.Links
	}
	if !slices.Contains(links["cmd/api/main.go"], "internal/auth/auth.go") || !slices.Contains(links["web/src/app.ts"], "web/src/session.ts") {
		t.Fatalf("links: %v", links)
	}
	if _, ok := links["web/src/private/hidden.ts"]; ok {
		t.Fatal("nested ignore failed")
	}
	if err := Save(root, idx); err != nil {
		t.Fatal(err)
	}
	prev, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	next, stats, err := Build(context.Background(), root, cfg, prev)
	if err != nil || stats.Read != 0 || stats.Reused != len(idx.Documents) {
		t.Fatalf("reuse: %+v %v", stats, err)
	}
	changed := filepath.Join(root, "internal", "auth", "auth.go")
	if err := os.WriteFile(changed, []byte("package auth\nfunc NewSession() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "worker", "jobs.py")); err != nil {
		t.Fatal(err)
	}
	_, stats, err = Build(context.Background(), root, cfg, next)
	if err != nil || stats.Read != 1 || stats.Removed != 1 {
		t.Fatalf("change: %+v %v", stats, err)
	}
}

func TestBinaryAndEmpty(t *testing.T) {
	root := t.TempDir()
	idx, _, err := Build(context.Background(), root, config.Default(), nil)
	if err != nil || len(idx.Documents) != 0 {
		t.Fatalf("empty: %v %v", idx, err)
	}
	if err := os.WriteFile(filepath.Join(root, "bad.py"), []byte{'x', 0, 'y'}, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "invalid.py"), []byte{0xff, 0xfe}, 0644); err != nil {
		t.Fatal(err)
	}
	idx, stats, err := Build(context.Background(), root, config.Default(), idx)
	if err != nil || len(idx.Documents) != 0 || stats.Skipped != 2 {
		t.Fatalf("binary: %+v %v", stats, err)
	}
}

func BenchmarkBuild(b *testing.B) {
	root := fixture(b)
	cfg := config.Default()
	idx, _, err := Build(context.Background(), root, cfg, nil)
	if err != nil {
		b.Fatal(err)
	}
	for _, incremental := range []bool{false, true} {
		name := "full"
		if incremental {
			name = "incremental"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var prev *Index
				if incremental {
					prev = idx
				}
				if _, _, err := Build(context.Background(), root, cfg, prev); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestChangedBinaryRemovesDocument(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "x.py")
	if err := os.WriteFile(file, []byte("def x(): pass"), 0644); err != nil {
		t.Fatal(err)
	}
	idx, _, err := Build(context.Background(), root, config.Default(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte{0, 0}, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, time.Now(), time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	idx, stats, err := Build(context.Background(), root, config.Default(), idx)
	if err != nil || len(idx.Documents) != 0 || stats.Removed != 1 {
		t.Fatalf("%+v %v", stats, err)
	}
}
