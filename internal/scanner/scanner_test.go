package scanner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/AdemGhalleb/ContextKit/internal/config"
)

func TestScanIgnoreAndLimits(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		".gitignore":            "ignored/\n*.generated.ts\n!keep.generated.ts\n",
		"ignored/a.go":          "package ignored",
		"src/.gitignore":        "private/\n",
		"src/private/a.py":      "pass",
		"src/a.go":              "package src",
		"src/drop.generated.ts": "x",
		"src/keep.generated.ts": "x",
		"src/skip.py":           "x",
		".env":                  "secret",
		"big.rs":                string(make([]byte, 100)),
	}
	for p, s := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config.Default()
	cfg.Exclude = append(cfg.Exclude, "skip.py")
	cfg.MaxFileBytes = 80
	got, err := Scan(context.Background(), root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, f := range got.Files {
		paths = append(paths, f.Path)
	}
	if want := []string{"src/a.go", "src/keep.generated.ts"}; !reflect.DeepEqual(paths, want) {
		t.Fatalf("got %v want %v", paths, want)
	}
}

func TestLanguageAndCancellation(t *testing.T) {
	for name, want := range map[string]string{"a.go": "Go", "a.rs": "Rust", "a.py": "Python", "a.tsx": "TypeScript", "a.jsx": "JavaScript", "A.java": "Java", "a.c": "C", "a.cpp": "C++", "a.cs": "C#", "a.rb": "Ruby", "a.php": "PHP", "a.kt": "Kotlin", "a.swift": "Swift", "a.yaml": "YAML", "Dockerfile": "Dockerfile", "unknown": " "} {
		if want == " " {
			want = ""
		}
		if got := Language(name); got != want {
			t.Errorf("%s: %q != %q", name, got, want)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Scan(ctx, t.TempDir(), config.Default())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
