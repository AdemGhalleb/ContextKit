package integrations

import (
	"strings"
	"testing"

	"github.com/AdemGhalleb/ContextKit/internal/indexer"
)

func TestArtifacts(t *testing.T) {
	idx := &indexer.Index{Overview: indexer.Overview{Languages: map[string]int{"Go": 2}, Frameworks: []string{"gin"}}}
	for _, c := range []struct{ tool, path, contains string }{
		{"claude", "CLAUDE.md", "contextkit context"},
		{"cursor", ".cursor/rules/contextkit.mdc", "alwaysApply: true"},
		{"copilot", ".github/copilot-instructions.md", "Languages: Go"},
		{"openai", ".contextkit/context.md", "export"},
	} {
		p, s, err := Artifact(c.tool, idx, "export")
		if err != nil || p != c.path || !strings.Contains(s, c.contains) {
			t.Errorf("%s: %s %s %v", c.tool, p, s, err)
		}
	}
	if _, _, err := Artifact("unknown", idx, ""); err == nil {
		t.Fatal("expected unknown integration error")
	}
}
