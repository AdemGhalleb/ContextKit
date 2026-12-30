package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommands(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../../testdata/atlas")); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (int, string, string) {
		t.Helper()
		var out, err bytes.Buffer
		args = append(args, "--root", root)
		code := Run(context.Background(), args, &out, &err)
		return code, out.String(), err.String()
	}
	for _, args := range [][]string{{"init"}, {"analyze", "--format", "json"}, {"map", "--format", "json"}, {"context", "--task", "authenticate session", "--format", "json"}, {"context", "--format", "xml"}, {"doctor"}} {
		code, out, err := run(args...)
		if code != 0 {
			t.Fatalf("%v: %d %s", args, code, err)
		}
		if len(args) > 2 && args[len(args)-1] == "json" && !json.Valid([]byte(out)) {
			t.Fatalf("invalid JSON: %s", out)
		}
	}
	for tool, path := range map[string]string{"claude": "CLAUDE.md", "cursor": ".cursor/rules/contextkit.mdc", "copilot": ".github/copilot-instructions.md", "openai": ".contextkit/context.md"} {
		code, _, err := run("integrate", "--tool", tool)
		if code != 0 {
			t.Fatalf("%s: %s", tool, err)
		}
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path))); err != nil || len(b) == 0 {
			t.Fatalf("%s: %v", path, err)
		}
		if code, _, _ := run("integrate", "--tool", tool); code == 0 {
			t.Fatalf("%s overwrote existing artifact", tool)
		}
	}
	if code, _, err := run("context", "--format", "bad"); code == 0 || !strings.Contains(err, "format") {
		t.Fatalf("invalid format: %d %s", code, err)
	}
	if code, _, _ := run("init"); code == 0 {
		t.Fatal("init overwrote config")
	}
}

func TestHelpAndErrors(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
	}{
		{nil, 0}, {[]string{"--help"}, 0}, {[]string{"context", "--help"}, 0}, {[]string{"unknown"}, 2}, {[]string{"context", "--unknown"}, 2},
	} {
		var out, err bytes.Buffer
		if code := Run(context.Background(), c.args, &out, &err); code != c.code {
			t.Errorf("%v: %d", c.args, code)
		}
	}
}
