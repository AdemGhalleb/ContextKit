<p align="center">
  <img src="docs/contextkit%20visual/logo.svg" width="88" alt="ContextKit logo">
</p>

<h1 align="center">ContextKit</h1>

<p align="center">
  <strong>Local repository context for coding assistants.</strong>
</p>

<p align="center">
  <picture>
    <source media="(prefers-reduced-motion: reduce)" srcset="docs/contextkit%20visual/contextkit-hero-poster.png">
    <img src="docs/contextkit%20visual/contextkit-hero.gif" width="900"
         alt="ContextKit scans a repository, ranks files for an API authentication task, fits them into an estimated token budget, and writes a context package.">
  </picture>
</p>

<p align="center"><sub>Repository analysis and task-based context generation · <a href="docs/contextkit%20visual/contextkit-hero.mp4">Watch as video</a></sub></p>

Give an assistant the files, symbols, and relationships relevant to a task without assembling them by hand.

ContextKit scans a repository, ranks files with local lexical and import signals, and builds a budgeted Markdown, XML, or JSON package. It runs offline with no API key. Selection reasons and omissions are included in the output.

## Install

Install Go 1.23 or newer, then run from this checkout.

```sh
go install ./cmd/contextkit
contextkit --help
```

Ensure your Go binary directory is on your PATH. Release archives for Linux, macOS, and Windows are built by the tag release workflow. Extract the archive for your platform and put the executable on your PATH.

## Quick start

Run these commands in a project directory.

```sh
contextkit init
contextkit analyze
contextkit context --task "Fix database connection pooling" --budget 8000
contextkit context --files src/auth,src/middleware --format json
```

Try the included fixture without changing your project.

```sh
contextkit context --root testdata/atlas --task "Authenticate session token" --budget 2000
```

## Terminal demonstration

```text
$ contextkit analyze --root testdata/atlas
# Repository overview

Files: 11

Languages: Go (3), Go module (1), JSON (1), Markdown (1), Python (1), TOML (1), TypeScript (3)
```

## Assistant workflows

| Workflow | Command | Artifact |
| --- | --- | --- |
| Claude Code | `contextkit integrate --tool claude` | `CLAUDE.md` |
| Cursor | `contextkit integrate --tool cursor` | `.cursor/rules/contextkit.mdc` |
| GitHub Copilot | `contextkit integrate --tool copilot` | `.github/copilot-instructions.md` |
| OpenAI-compatible or other clients | `contextkit integrate --tool openai` | `.contextkit/context.md` for manual use |

Instruction files describe the project and how to request a task package. Existing files are preserved unless you pass `--force`. Generic exports are plain context documents for your client to consume.

## How it works

1. Scan supported files using repository ignore rules and configured exclusions.
2. Extract Go declarations with the Go parser and use language-specific patterns for other source files.
3. Resolve supported local imports and record manifests, tests, and project layout.
4. Rank task terms using BM25, symbol and path matches, and nearby relationships.
5. Fit full files or line excerpts into the requested estimated token budget.

The index lives in `.contextkit/index.json` and is reused on later runs. `contextkit watch --task "..." ` refreshes the index and writes `.contextkit/context.md` when files change.

## Reference

- [CLI commands](docs/cli.md)
- [Configuration](docs/configuration.md)
- [Architecture and analysis limits](docs/architecture.md)
- [Integration guide](docs/integrations.md)
- [Benchmarks](docs/benchmarks.md)
- [Contributing](CONTRIBUTING.md)

## License

[MIT](LICENSE)
