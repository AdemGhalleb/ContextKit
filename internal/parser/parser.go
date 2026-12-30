// Package parser extracts declarations and imports. Go uses go/ast; other
// languages use conservative line-oriented patterns and are not full parsers.
package parser

import (
	"bufio"
	"bytes"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"
)

type Symbol struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Line int    `json:"line"`
	End  int    `json:"end"`
}

type Result struct {
	Symbols    []Symbol `json:"symbols"`
	Imports    []string `json:"imports"`
	Diagnostic string   `json:"diagnostic,omitempty"`
}

type pattern struct {
	re   *regexp.Regexp
	kind string
}

func pat(kind, expr string) pattern { return pattern{regexp.MustCompile(expr), kind} }

var declarations = map[string][]pattern{
	"Python":     {pat("function", `^\s*(?:async\s+)?def\s+(\w+)`), pat("class", `^\s*class\s+(\w+)`)},
	"JavaScript": {pat("function", `^\s*(?:export\s+(?:default\s+)?)?(?:async\s+)?function\s+(\w+)`), pat("class", `^\s*(?:export\s+(?:default\s+)?)?class\s+(\w+)`), pat("binding", `^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)`)},
	"TypeScript": {pat("function", `^\s*(?:export\s+(?:default\s+)?)?(?:async\s+)?function\s+(\w+)`), pat("type", `^\s*(?:export\s+)?(?:declare\s+)?(class|interface|type|enum)\s+(\w+)`), pat("binding", `^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)`)},
	"Rust":       {pat("function", `^\s*(?:pub(?:\([^)]*\))?\s+)?(?:async\s+)?fn\s+(\w+)`), pat("type", `^\s*(?:pub(?:\([^)]*\))?\s+)?(?:struct|enum|trait|type|mod)\s+(\w+)`)},
	"Java":       {pat("type", `^\s*(?:(?:public|private|protected|abstract|final|static)\s+)*(?:class|interface|enum|record)\s+(\w+)`), pat("method", `^\s*(?:public|private|protected)\s+(?:(?:static|final|abstract|synchronized)\s+)*[\w<>\[\],.?]+\s+(\w+)\s*\(`)},
	"Kotlin":     {pat("function", `^\s*(?:(?:public|private|internal|override|suspend)\s+)*fun\s+(\w+)`), pat("type", `^\s*(?:(?:public|private|data|sealed|enum|open)\s+)*(?:class|interface|object)\s+(\w+)`)},
	"Swift":      {pat("function", `^\s*(?:(?:public|private|internal|static|mutating)\s+)*func\s+(\w+)`), pat("type", `^\s*(?:(?:public|private|internal|final)\s+)*(?:class|struct|enum|protocol|extension)\s+(\w+)`)},
	"C#":         {pat("type", `^\s*(?:(?:public|private|internal|abstract|sealed|static|partial)\s+)*(?:class|struct|interface|enum|record)\s+(\w+)`), pat("method", `^\s*(?:public|private|protected|internal)\s+(?:(?:static|async|virtual|override)\s+)*[\w<>\[\],.?]+\s+(\w+)\s*\(`)},
	"Ruby":       {pat("function", `^\s*def\s+(?:self\.)?(\w+[!?=]?)`), pat("type", `^\s*(?:class|module)\s+([\w:]+)`)},
	"PHP":        {pat("function", `^\s*(?:(?:public|private|protected|static|final)\s+)*function\s+(\w+)`), pat("type", `^\s*(?:(?:abstract|final)\s+)*(?:class|interface|trait|enum)\s+(\w+)`)},
	"C":          {pat("type", `^\s*(?:typedef\s+)?(?:struct|enum|union)\s+(\w+)`), pat("function", `^\s*[\w*]+(?:\s+|\s*\*\s*)(\w+)\s*\([^;]*\)\s*\{`)},
	"C++":        {pat("type", `^\s*(?:class|struct|enum|namespace)\s+(\w+)`), pat("function", `^\s*[\w:*&<>]+\s+(\w+)\s*\([^;]*\)\s*\{`)},
}

var importPatterns = map[string][]*regexp.Regexp{
	"Python":     {regexp.MustCompile(`^\s*from\s+([.\w]+)\s+import\b`), regexp.MustCompile(`^\s*import\s+([\w.]+)`)},
	"JavaScript": {regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*|\brequire\s*\(\s*)["']([^"']+)["']`)},
	"TypeScript": {regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*|\brequire\s*\(\s*)["']([^"']+)["']`)},
	"Rust":       {regexp.MustCompile(`^\s*(?:pub\s+)?use\s+([\w:]+)`), regexp.MustCompile(`^\s*(?:pub\s+)?mod\s+(\w+)\s*;`)},
	"Java":       {regexp.MustCompile(`^\s*import\s+(?:static\s+)?([\w.]+)`)},
	"Kotlin":     {regexp.MustCompile(`^\s*import\s+([\w.]+)`)},
	"C#":         {regexp.MustCompile(`^\s*using\s+([\w.]+)\s*;`)},
	"C":          {regexp.MustCompile(`^\s*#\s*include\s*"([^"]+)"`)},
	"C++":        {regexp.MustCompile(`^\s*#\s*include\s*"([^"]+)"`)},
	"C/C++":      {regexp.MustCompile(`^\s*#\s*include\s*"([^"]+)"`)},
	"Ruby":       {regexp.MustCompile(`^\s*require_relative\s*\(?\s*["']([^"']+)["']`)},
	"PHP":        {regexp.MustCompile(`^\s*use\s+([\w\\]+)`)},
	"Swift":      {regexp.MustCompile(`^\s*import\s+(\w+)`)},
}

func Extract(lang string, data []byte) Result {
	if lang == "Go" {
		return extractGo(data)
	}
	var out Result
	s := bufio.NewScanner(bytes.NewReader(data))
	s.Buffer(make([]byte, 4096), len(data)+1)
	line := 0
	for s.Scan() {
		line++
		text := s.Text()
		patterns := declarations[lang]
		if lang == "C/C++" {
			patterns = declarations["C++"]
		}
		for _, p := range patterns {
			m := p.re.FindStringSubmatch(text)
			if len(m) > 1 {
				name := m[len(m)-1]
				out.Symbols = append(out.Symbols, Symbol{name, p.kind, line, line})
				break
			}
		}
		for _, re := range importPatterns[lang] {
			for _, m := range re.FindAllStringSubmatch(text, -1) {
				out.Imports = append(out.Imports, m[1])
			}
		}
	}
	if err := s.Err(); err != nil {
		out.Diagnostic = err.Error()
	}
	return out
}

func extractGo(data []byte) Result {
	var out Result
	fs := token.NewFileSet()
	f, err := goparser.ParseFile(fs, "source.go", data, goparser.AllErrors)
	if err != nil {
		out.Diagnostic = err.Error()
	}
	if f == nil {
		return out
	}
	add := func(name, kind string, n ast.Node) {
		out.Symbols = append(out.Symbols, Symbol{name, kind, fs.Position(n.Pos()).Line, fs.Position(n.End()).Line})
	}
	for _, imp := range f.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil {
			out.Imports = append(out.Imports, p)
		}
	}
	for _, d := range f.Decls {
		switch v := d.(type) {
		case *ast.FuncDecl:
			kind := "function"
			if v.Recv != nil {
				kind = "method"
			}
			add(v.Name.Name, kind, v)
		case *ast.GenDecl:
			for _, spec := range v.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					add(s.Name.Name, "type", s)
				case *ast.ValueSpec:
					for _, n := range s.Names {
						if n.Name != "_" {
							add(n.Name, strings.ToLower(v.Tok.String()), s)
						}
					}
				}
			}
		}
	}
	return out
}
