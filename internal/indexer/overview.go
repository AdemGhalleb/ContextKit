package indexer

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

func summarize(root string, docs []Document) Overview {
	o := Overview{Languages: map[string]int{}}
	frameworks := map[string]bool{}
	for _, d := range docs {
		p := d.Path
		base := strings.ToLower(path.Base(p))
		o.Languages[d.Language]++
		switch base {
		case "go.mod", "cargo.toml", "package.json", "pyproject.toml", "pom.xml", "build.gradle", "build.gradle.kts", "gemfile", "composer.json", "pubspec.yaml", "package.swift":
			o.Packages = append(o.Packages, p)
			o.ConfigFiles = append(o.ConfigFiles, p)
		}
		switch base {
		case "dockerfile", "makefile", "tsconfig.json", "go.sum", "requirements.txt", "appsettings.json":
			o.ConfigFiles = append(o.ConfigFiles, p)
		}
		if d.Language == "Markdown" {
			o.Docs = append(o.Docs, p)
		}
		if IsTest(p) {
			o.Tests = append(o.Tests, p)
		}
		if base == "main.go" || base == "main.rs" || base == "__main__.py" || base == "manage.py" || base == "main.swift" || base == "program.cs" || base == "index.ts" || base == "index.js" {
			o.EntryPoints = append(o.EntryPoints, p)
		}
		if base == "package.json" || base == "go.mod" || base == "requirements.txt" || base == "pyproject.toml" || base == "cargo.toml" || base == "gemfile" || base == "composer.json" || base == "pom.xml" {
			b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
			if err != nil {
				continue
			}
			lower := strings.ToLower(string(b))
			for _, f := range []string{"react", "next", "vue", "express", "nestjs", "django", "flask", "fastapi", "gin", "echo", "fiber", "spring", "rails", "laravel", "tokio", "axum"} {
				if strings.Contains(lower, f) {
					frameworks[f] = true
				}
			}
		}
	}
	for f := range frameworks {
		o.Frameworks = append(o.Frameworks, f)
	}
	sort.Strings(o.Frameworks)
	return o
}

func IsTest(p string) bool {
	p = strings.ToLower(p)
	b := path.Base(p)
	return strings.Contains("/"+p, "/tests/") || strings.Contains("/"+p, "/test/") || strings.HasSuffix(b, "_test.go") || strings.HasPrefix(b, "test_") || strings.Contains(b, ".test.") || strings.Contains(b, ".spec.") || strings.HasSuffix(b, "test.java") || strings.HasSuffix(b, "_spec.rb")
}

func moduleName(root string) string {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], "\"")
		}
	}
	return ""
}

// PackageDependencies returns declared npm dependencies for display.
func PackageDependencies(root string) []string {
	b, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return nil
	}
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
		Dev          map[string]string `json:"devDependencies"`
	}
	if json.Unmarshal(b, &pkg) != nil {
		return nil
	}
	var out []string
	for k := range pkg.Dependencies {
		out = append(out, k)
	}
	for k := range pkg.Dev {
		if _, ok := pkg.Dependencies[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
