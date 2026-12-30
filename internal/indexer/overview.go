package indexer

import (
	"path"
	"sort"
	"strings"

	"github.com/AdemGhalleb/ContextKit/internal/config"
)

func summarize(root string, docs []Document, cfg config.Config) (Overview, error) {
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
		if isManifest(base) {
			data, err := ReadFile(root, d.File, cfg.MaxFileBytes)
			if err != nil {
				return o, err
			}
			m := manifest(p, string(data))
			o.Manifests = append(o.Manifests, m)
			for _, dep := range m.Dependencies {
				lower := strings.ToLower(dep)
				for _, f := range []string{"react", "next", "vue", "express", "nestjs", "django", "flask", "fastapi", "gin", "echo", "fiber", "spring", "rails", "laravel", "tokio", "axum"} {
					if strings.Contains(lower, f) {
						frameworks[f] = true
					}
				}
			}
		}
	}
	for f := range frameworks {
		o.Frameworks = append(o.Frameworks, f)
	}
	sort.Strings(o.Frameworks)
	return o, nil
}

func IsTest(p string) bool {
	p = strings.ToLower(p)
	b := path.Base(p)
	return strings.Contains("/"+p, "/tests/") || strings.Contains("/"+p, "/test/") || strings.HasSuffix(b, "_test.go") || strings.HasPrefix(b, "test_") || strings.Contains(b, ".test.") || strings.Contains(b, ".spec.") || strings.HasSuffix(b, "test.java") || strings.HasSuffix(b, "_spec.rb")
}
