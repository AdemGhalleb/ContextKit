# Configuration

Run `contextkit init` to create `.contextkit.json` in the repository root. Missing fields retain defaults.

```json
{
  "exclude": [".git", ".contextkit", "node_modules", "vendor", "dist", "build", "target", ".venv", "__pycache__", ".env", ".env.*", "*.pem", "*.key", "credentials*.json"],
  "max_file_bytes": 262144,
  "budget": 8000,
  "workers": 4,
  "weights": {
    "lexical": 1,
    "symbols": 2,
    "path": 2,
    "related": 0.35
  }
}
```

Exclusions match names at any depth unless the pattern contains a slash. Patterns support segment globs and `**`. Configured exclusions take precedence over `.gitignore` negation. Setting `exclude` replaces the default list, so retain the defaults you need. The `.git` and `.contextkit` directories are always excluded.

The scanner reads nested `.gitignore` files and supports directory patterns, anchored paths, negation and recursive globs. It does not consult global Git excludes or the Git index. Ignored directories are pruned, so a child cannot be re-included without re-including its parent.

`max_file_bytes` must be between 1 byte and 64 MiB. `budget` must be between 256 and 10,000,000 estimated tokens. `workers` must be between 1 and 64. Ranking weights must be nonnegative. CLI budget overrides the configured value. Unknown configuration fields produce an error.

The cache contains file paths, symbols, imports and term counts. Treat it as local project data and keep `.contextkit/` out of version control. Exclusions reduce accidental inclusion of common sensitive files but cannot identify every sensitive value. Review packages before sharing them.
