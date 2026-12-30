package scanner

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type rule struct {
	base, pattern         string
	negate, dir, anchored bool
}

func readRules(root, rel string) ([]rule, error) {
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel), ".gitignore"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rules []rule
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimRight(s.Text(), " \r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		r := rule{base: rel}
		if strings.HasPrefix(line, "!") {
			r.negate = true
			line = line[1:]
		}
		if strings.HasPrefix(line, `\#`) || strings.HasPrefix(line, `\!`) {
			line = line[1:]
		}
		r.dir = strings.HasSuffix(line, "/")
		line = strings.TrimSuffix(line, "/")
		r.anchored = strings.HasPrefix(line, "/") || strings.Contains(line, "/")
		r.pattern = strings.TrimPrefix(line, "/")
		if r.pattern != "" {
			rules = append(rules, r)
		}
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("read ignore rules: %w", err)
	}
	return rules, nil
}

// glob matches path segments, including the recursive ** segment.
func glob(pattern, name string) bool {
	if strings.HasSuffix(pattern, "/**") && name == strings.TrimSuffix(pattern, "/**") {
		return false
	}
	p, n := strings.Split(pattern, "/"), strings.Split(name, "/")
	var match func(int, int) bool
	match = func(i, j int) bool {
		if i == len(p) {
			return j == len(n)
		}
		if p[i] == "**" {
			if match(i+1, j) {
				return true
			}
			return j < len(n) && match(i, j+1)
		}
		if j == len(n) {
			return false
		}
		ok, _ := path.Match(p[i], n[j])
		return ok && match(i+1, j+1)
	}
	return match(0, 0)
}

func ignored(rel string, isDir bool, rules []rule) bool {
	result := false
	for _, r := range rules {
		if r.dir && !isDir {
			continue
		}
		local := rel
		if r.base != "" {
			if !strings.HasPrefix(rel, r.base+"/") {
				continue
			}
			local = strings.TrimPrefix(rel, r.base+"/")
		}
		if !r.anchored {
			local = path.Base(local)
		}
		if glob(r.pattern, local) {
			result = !r.negate
		}
	}
	return result
}
