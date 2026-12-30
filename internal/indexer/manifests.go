package indexer

import (
	"encoding/json"
	"encoding/xml"
	"path"
	"regexp"
	"sort"
	"strings"
)

var quotedDependency = regexp.MustCompile(`["']([^"']+)["']`)
var projectDependencies = regexp.MustCompile(`(?s)\bdependencies\s*=\s*\[([^\]]*)\]`)
var gradleDependency = regexp.MustCompile(`(?:implementation|api|testImplementation|runtimeOnly)\s*\(?\s*["']([^"']+)["']`)

// Manifest records declarations found in common project manifests. Dependency
// lists are best effort and do not resolve transitive dependencies.
type Manifest struct {
	Path         string   `json:"path"`
	Manager      string   `json:"manager"`
	Name         string   `json:"name,omitempty"`
	Dependencies []string `json:"dependencies,omitempty"`
	Diagnostic   string   `json:"diagnostic,omitempty"`
}

func isManifest(base string) bool {
	switch base {
	case "go.mod", "package.json", "cargo.toml", "pyproject.toml", "requirements.txt", "pom.xml", "gemfile", "composer.json", "build.gradle", "build.gradle.kts", "package.swift":
		return true
	}
	return false
}

func manifest(p, data string) Manifest {
	m := Manifest{Path: p}
	seen := map[string]bool{}
	add := func(s string) {
		if s != "" && !seen[s] {
			m.Dependencies = append(m.Dependencies, s)
			seen[s] = true
		}
	}
	lines := strings.Split(data, "\n")
	switch strings.ToLower(path.Base(p)) {
	case "go.mod":
		m.Manager = "Go modules"
		block := false
		for _, line := range lines {
			line = strings.TrimSpace(strings.SplitN(line, "//", 2)[0])
			f := strings.Fields(line)
			if len(f) == 0 {
				continue
			}
			if f[0] == "module" && len(f) > 1 {
				m.Name = strings.Trim(f[1], "\"")
				continue
			}
			if f[0] == "require" {
				if len(f) > 1 && f[1] == "(" {
					block = true
				} else if len(f) > 1 {
					add(f[1])
				}
			} else if block {
				if f[0] == ")" {
					block = false
				} else {
					add(f[0])
				}
			}
		}
	case "package.json", "composer.json":
		m.Manager = "npm"
		if strings.EqualFold(path.Base(p), "composer.json") {
			m.Manager = "Composer"
		}
		var v struct {
			Name           string                     `json:"name"`
			PackageManager string                     `json:"packageManager"`
			Dependencies   map[string]json.RawMessage `json:"dependencies"`
			Dev            map[string]json.RawMessage `json:"devDependencies"`
			Require        map[string]json.RawMessage `json:"require"`
			RequireDev     map[string]json.RawMessage `json:"require-dev"`
		}
		if err := json.Unmarshal([]byte(data), &v); err != nil {
			m.Diagnostic = err.Error()
			break
		}
		m.Name = v.Name
		if v.PackageManager != "" {
			m.Manager = strings.Split(v.PackageManager, "@")[0]
		}
		for _, deps := range []map[string]json.RawMessage{v.Dependencies, v.Dev, v.Require, v.RequireDev} {
			for k := range deps {
				add(k)
			}
		}
	case "cargo.toml", "pyproject.toml":
		m.Manager = "Cargo"
		if strings.EqualFold(path.Base(p), "pyproject.toml") {
			m.Manager = "Python packaging"
			for _, group := range projectDependencies.FindAllStringSubmatch(data, -1) {
				for _, v := range quotedDependency.FindAllStringSubmatch(group[1], -1) {
					f := strings.FieldsFunc(v[1], func(r rune) bool { return strings.ContainsRune("=<>!~[ ;", r) })
					if len(f) > 0 {
						add(f[0])
					}
				}
			}
		}
		section := ""
		for _, line := range lines {
			line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
			if strings.HasPrefix(line, "[") {
				section = strings.Trim(line, "[]")
				continue
			}
			kv := strings.SplitN(line, "=", 2)
			if len(kv) != 2 {
				continue
			}
			key := strings.Trim(strings.TrimSpace(kv[0]), "\"'")
			if section == "dependencies" || section == "dev-dependencies" || section == "build-dependencies" || strings.HasPrefix(section, "target.") && strings.HasSuffix(section, ".dependencies") {
				add(key)
			}
			if (section == "package" || section == "project" || section == "tool.poetry") && key == "name" {
				m.Name = strings.Trim(strings.TrimSpace(kv[1]), "\"'")
			}
		}
	case "requirements.txt":
		m.Manager = "pip"
		for _, line := range lines {
			f := strings.FieldsFunc(strings.TrimSpace(line), func(r rune) bool { return strings.ContainsRune("=<>!~[ #;", r) })
			if len(f) > 0 && !strings.HasPrefix(f[0], "-") {
				add(f[0])
			}
		}
	case "pom.xml":
		m.Manager = "Maven"
		var v struct {
			Artifact     string `xml:"artifactId"`
			Dependencies []struct {
				Artifact string `xml:"artifactId"`
			} `xml:"dependencies>dependency"`
		}
		if err := xml.Unmarshal([]byte(data), &v); err != nil {
			m.Diagnostic = err.Error()
			break
		}
		m.Name = v.Artifact
		for _, d := range v.Dependencies {
			add(d.Artifact)
		}
	case "gemfile":
		m.Manager = "Bundler"
		for _, line := range lines {
			f := strings.Fields(line)
			if len(f) > 1 && f[0] == "gem" {
				add(strings.Trim(strings.TrimSuffix(f[1], ","), "\"'"))
			}
		}
	case "build.gradle", "build.gradle.kts":
		m.Manager = "Gradle"
		for _, v := range gradleDependency.FindAllStringSubmatch(data, -1) {
			add(v[1])
		}
	case "package.swift":
		m.Manager = "Swift Package Manager"
	}
	sort.Strings(m.Dependencies)
	return m
}
