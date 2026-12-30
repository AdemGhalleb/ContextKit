package indexer

import (
	"slices"
	"testing"

	"github.com/AdemGhalleb/ContextKit/internal/scanner"
)

func TestRustAndJavaLinks(t *testing.T) {
	docs := []Document{
		{File: scanner.File{Path: "src/lib.rs", Language: "Rust"}, Imports: []string{"crate::pool::Pool"}},
		{File: scanner.File{Path: "src/pool.rs", Language: "Rust"}},
		{File: scanner.File{Path: "src/main/java/app/Main.java", Language: "Java"}, Imports: []string{"app.Session"}},
		{File: scanner.File{Path: "src/main/java/app/Session.java", Language: "Java"}},
	}
	connect(nil, docs)
	if !slices.Contains(docs[0].Links, "src/pool.rs") {
		t.Fatalf("Rust links: %v", docs[0].Links)
	}
	if !slices.Contains(docs[2].Links, "src/main/java/app/Session.java") {
		t.Fatalf("Java links: %v", docs[2].Links)
	}
}
