package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitLoadAndValidation(t *testing.T) {
	root := t.TempDir()
	cfg, err := Load(root)
	if err != nil || cfg.Budget != 8000 {
		t.Fatalf("defaults: %+v %v", cfg, err)
	}
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	if err := Init(root); err == nil {
		t.Fatal("expected existing file error")
	}
	if _, err := Load(root); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"{", "{\"workers\":0}", "{\"budget\":12}", "{\"max_file_bytes\":-1}"} {
		if err := os.WriteFile(filepath.Join(root, Filename), []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(root); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
