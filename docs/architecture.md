# Architecture

ContextKit is a single Go executable using the standard library. The CLI coordinates a set of local packages.

| Package | Responsibility |
| --- | --- |
| `scanner` | Walk directories, apply ignore rules, identify file types |
| `parser` | Extract declarations and imports |
| `indexer` | Process files concurrently, persist metadata, resolve local links and summarize manifests |
| `retrieval` | Rank files with BM25, symbol, path, test and relationship signals |
| `contextpack` | Select files and excerpts, deduplicate and render packages |
| `tokenizer` | Estimate output size |
| `integrations` | Write assistant instruction files or generic exports |
| `watcher` | Poll metadata and update changed index entries |
| `config` | Load and validate project settings |

## Analysis boundaries

Go uses `go/parser` and `go/ast`. Other languages use conservative line-oriented declaration and import patterns. These patterns can miss multiline declarations, macros, aliases and dynamically resolved imports. They do not perform type checking or build-system evaluation.

Local graph resolution covers Go modules, relative JavaScript and TypeScript imports, common Python module paths, Java and Kotlin class paths, Rust module paths, Ruby relative imports and quoted C/C++ includes. Other imports are recorded as declared strings. Package manifest extraction is best effort and does not resolve transitive dependencies. Framework detection uses declared dependency names.

The index is refreshed from file size and modification time. A file changed while preserving both can require `--rebuild`. Directory metadata is scanned on each watch interval. Configuration changes require restarting watch. The index is written as JSON in a local cache.

## Budget and selection

The estimator uses one token per three UTF-8 bytes, rounded up. It is deterministic and intentionally approximate. Actual token counts depend on the target model and can differ substantially. Budgets apply to the rendered package, including metadata and omission summaries. Excerpts are line windows near task matches and may omit surrounding definitions.

The optional `retrieval.Semantic` interface can add scores to the offline ranker. No semantic provider is bundled.
