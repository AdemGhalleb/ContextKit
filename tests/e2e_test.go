package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestExecutable(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../testdata/atlas")); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "contextkit")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, "../cmd/contextkit")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, b)
	}
	cmd := exec.Command(bin, "context", "--root", root, "--task", "authenticate session", "--format", "json", "--budget", "1000")
	b, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var pack struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	if err := json.Unmarshal(b, &pack); err != nil || len(pack.Files) == 0 {
		t.Fatalf("output: %s %v", b, err)
	}
}
