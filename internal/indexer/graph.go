package indexer

import (
	"path"
	"strings"
)

// connect resolves imports against indexed files. Unresolved imports remain
// available in Imports and are never guessed to be local dependencies.
func connect(manifests []Manifest, docs []Document) {
	modules := map[string]string{}
	for _, m := range manifests {
		if m.Manager == "Go modules" && m.Name != "" {
			modules[m.Name] = path.Dir(m.Path)
		}
	}
	files := map[string]bool{}
	dirs := map[string][]string{}
	for _, d := range docs {
		files[d.Path] = true
		if d.Language == "Go" && !IsTest(d.Path) {
			dirs[path.Dir(d.Path)] = append(dirs[path.Dir(d.Path)], d.Path)
		}
	}
	for i := range docs {
		d := &docs[i]
		d.Links = nil
		seen := map[string]bool{}
		add := func(p string) {
			if p != d.Path && files[p] && !seen[p] {
				d.Links = append(d.Links, p)
				seen[p] = true
			}
		}
		for _, imp := range d.Imports {
			module := ""
			if d.Language == "Go" {
				for name := range modules {
					if (imp == name || strings.HasPrefix(imp, name+"/")) && len(name) > len(module) {
						module = name
					}
				}
			}
			if module != "" {
				dir := path.Join(modules[module], strings.TrimPrefix(strings.TrimPrefix(imp, module), "/"))
				for _, p := range dirs[dir] {
					add(p)
				}
				continue
			}
			var candidates []string
			dir := path.Dir(d.Path)
			switch d.Language {
			case "JavaScript", "TypeScript", "Ruby", "C", "C++", "C/C++":
				if strings.HasPrefix(imp, ".") || d.Language == "Ruby" || d.Language == "C" || d.Language == "C++" || d.Language == "C/C++" {
					candidates = append(candidates, path.Join(dir, imp))
				}
			case "Python":
				if strings.HasPrefix(imp, ".") {
					n := len(imp) - len(strings.TrimLeft(imp, "."))
					for j := 1; j < n; j++ {
						dir = path.Dir(dir)
					}
					candidates = append(candidates, path.Join(dir, strings.ReplaceAll(imp[n:], ".", "/")))
				} else {
					candidates = append(candidates, strings.ReplaceAll(imp, ".", "/"))
				}
			case "Java", "Kotlin":
				candidates = append(candidates, strings.ReplaceAll(imp, ".", "/"))
				for _, other := range docs {
					if strings.HasSuffix(strings.TrimSuffix(other.Path, path.Ext(other.Path)), "/"+strings.ReplaceAll(imp, ".", "/")) {
						add(other.Path)
					}
				}
			}
			for _, c := range candidates {
				for _, suffix := range []string{"", ".ts", ".tsx", ".js", ".jsx", ".py", ".rb", ".h", ".hpp", "/index.ts", "/index.js", "/__init__.py"} {
					add(c + suffix)
				}
			}
		}
	}
}
