# Contributing

Use Go 1.23 or newer. From the repository root, run

```sh
go test ./...
go vet ./...
go test -race ./...
```

The race detector requires a supported platform and C toolchain. Format Go changes with `gofmt`. Add focused tests for behavior changes and use `testdata/atlas` for repository-level scenarios.

Keep analysis deterministic and offline by default. Document language-specific limitations when adding extraction or resolution rules. Benchmark changes to scanning, indexing, ranking or package generation with the commands in [the benchmark guide](docs/benchmarks.md).

Use descriptive conventional commits. Open a pull request with the behavior change, verification results and any compatibility considerations.
