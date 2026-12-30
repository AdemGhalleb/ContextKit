// Package benchdata creates deterministic repositories for performance tests.
package benchdata

import (
	"fmt"
	"os"
	"path/filepath"
)

func Generate(root string, count int) error {
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/bench\n\ngo 1.23\n"), 0644); err != nil {
		return err
	}
	for i := 0; i < count; i++ {
		dir := filepath.Join(root, fmt.Sprintf("pkg%03d", i/20))
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		content := fmt.Sprintf("package pkg%03d\n\n// Session%d stores a connection session.\ntype Session%d struct { ID string }\n\nfunc Connect%d(id string) Session%d { return Session%d{ID: id} }\n", i/20, i, i, i, i, i)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("file%05d.go", i)), []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}
