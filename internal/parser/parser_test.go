package parser

import "testing"

func TestExtract(t *testing.T) {
	cases := []struct{ lang, source, name, imp string }{
		{"Go", "package x\nimport \"example.com/a\"\nfunc Authenticate() {}", "Authenticate", "example.com/a"},
		{"Python", "from app.db import connect\nclass Pool:\n    def acquire(self): pass", "Pool", "app.db"},
		{"TypeScript", "import {x} from './x';\nexport interface Session {}", "Session", "./x"},
		{"Java", "import com.app.Session;\npublic class Account {}", "Account", "com.app.Session"},
		{"Rust", "use crate::pool;\npub struct Pool {}", "Pool", "crate::pool"},
		{"Ruby", "require_relative 'pool'\nclass Session", "Session", "pool"},
		{"PHP", "use App\\Session;\nclass Account {}", "Account", "App\\Session"},
		{"C++", "#include \"pool.hpp\"\nclass Pool {};", "Pool", "pool.hpp"},
		{"C#", "using App.Core;\npublic class Pool {}", "Pool", "App.Core"},
		{"Kotlin", "import app.Session\nclass Pool", "Pool", "app.Session"},
		{"Swift", "import Foundation\nstruct Pool {}", "Pool", "Foundation"},
	}
	for _, c := range cases {
		t.Run(c.lang, func(t *testing.T) {
			r := Extract(c.lang, []byte(c.source))
			if len(r.Symbols) == 0 || r.Symbols[0].Name != c.name {
				t.Fatalf("symbols: %+v", r.Symbols)
			}
			if len(r.Imports) == 0 || r.Imports[0] != c.imp {
				t.Fatalf("imports: %+v", r.Imports)
			}
		})
	}
}

func TestMalformedGo(t *testing.T) {
	if r := Extract("Go", []byte("package !\nfunc")); r.Diagnostic == "" {
		t.Fatal("expected parse diagnostic")
	}
}
