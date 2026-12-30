package indexer

import (
	"strings"
	"unicode"
)

// Tokens splits identifiers at punctuation and camel-case boundaries.
func Tokens(s string) []string {
	r := []rune(s)
	var out []string
	start := -1
	flush := func(end int) {
		if start >= 0 {
			t := strings.ToLower(string(r[start:end]))
			if len(t) > 1 {
				out = append(out, t)
			}
			start = -1
		}
	}
	for i, c := range r {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
			flush(i)
			continue
		}
		if start >= 0 && unicode.IsUpper(c) && i > start && (unicode.IsLower(r[i-1]) || (i+1 < len(r) && unicode.IsLower(r[i+1]) && unicode.IsUpper(r[i-1]))) {
			flush(i)
		}
		if start < 0 {
			start = i
		}
	}
	flush(len(r))
	return out
}

func Terms(s string) map[string]int {
	m := make(map[string]int)
	for _, t := range Tokens(s) {
		m[t]++
	}
	return m
}
