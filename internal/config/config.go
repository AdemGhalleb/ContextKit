// Package config loads and validates project settings.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const Filename = ".contextkit.json"

type Weights struct {
	Lexical float64 `json:"lexical"`
	Symbols float64 `json:"symbols"`
	Path    float64 `json:"path"`
	Related float64 `json:"related"`
}

type Config struct {
	Exclude      []string `json:"exclude"`
	MaxFileBytes int64    `json:"max_file_bytes"`
	Budget       int      `json:"budget"`
	Workers      int      `json:"workers"`
	Weights      Weights  `json:"weights"`
}

func Default() Config {
	return Config{Exclude: []string{".git", ".contextkit", "node_modules", "vendor", "dist", "build", "target", ".venv", "__pycache__", ".env", ".env.*", "*.pem", "*.key", "credentials*.json"}, MaxFileBytes: 256 * 1024, Budget: 8000, Workers: 4, Weights: Weights{1, 2, 2, 0.35}}
}

func Load(root string) (Config, error) {
	c := Default()
	b, err := os.ReadFile(filepath.Join(root, Filename))
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return c, fmt.Errorf("read configuration: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&c); err != nil {
		return c, fmt.Errorf("parse configuration: %w", err)
	}
	if err = decoder.Decode(&struct{}{}); err != io.EOF {
		return c, fmt.Errorf("configuration must contain one JSON object")
	}
	return c, c.Validate()
}

func (c Config) Validate() error {
	if c.MaxFileBytes < 1 || c.MaxFileBytes > 64*1024*1024 {
		return fmt.Errorf("max_file_bytes must be between 1 and 67108864")
	}
	if c.Budget < 256 || c.Budget > 10000000 {
		return fmt.Errorf("budget must be between 256 and 10000000")
	}
	if c.Workers < 1 || c.Workers > 64 {
		return fmt.Errorf("workers must be between 1 and 64")
	}
	if c.Weights.Lexical < 0 || c.Weights.Symbols < 0 || c.Weights.Path < 0 || c.Weights.Related < 0 {
		return fmt.Errorf("ranking weights must be nonnegative")
	}
	return nil
}

// Init creates a configuration without overwriting an existing file.
func Init(root string) error {
	b, err := json.MarshalIndent(Default(), "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(root, Filename), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if _, err = f.Write(append(b, '\n')); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
