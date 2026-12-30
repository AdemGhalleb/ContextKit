# CLI reference

All commands accept `--root DIR`, defaulting to the current directory. Use `contextkit COMMAND --help` for flags.

| Command | Purpose |
| --- | --- |
| `init` | Create `.contextkit.json` without replacing an existing file |
| `analyze` | Summarize languages, layout, manifests, entry points, tests and docs |
| `map` | List indexed files and resolved local imports |
| `context` | Generate a context package |
| `integrate` | Write an assistant instruction file or generic export |
| `watch` | Poll for changes and refresh the index and Markdown package |
| `doctor` | Show index reuse, skipped files and parse diagnostics |
| `version` | Print the installed version |

`analyze` and `map` accept `--format markdown|json`. Index-using commands accept `--rebuild` to discard cached analysis.

For `context`, use `--task TEXT`, `--files PATHS`, `--budget N`, `--format markdown|xml|json`, and `--output FILE`. Paths are comma-separated and relative to the repository. A directory selects its descendants. Glob patterns use Go's path matching syntax. Each requested path must match at least one indexed file.

`watch` accepts `--task`, `--files`, `--budget`, `--output` and `--interval` (default `2s`). Stop it with Ctrl+C. The default output is inside `.contextkit`. If you choose an output inside the scanned tree, exclude it to prevent repeated updates.

`integrate --tool claude|cursor|copilot|openai|generic` refuses to replace an existing file unless `--force` is given. Review generated instructions before committing them.

Exit status is 0 for success, 1 for an execution error, and 2 for an invalid command or flag. Machine-readable output goes to stdout. Diagnostics go to stderr.
