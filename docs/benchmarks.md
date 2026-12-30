# Benchmarks

Run the reproducible benchmarks from the repository root.

```sh
go test ./internal/scanner ./internal/indexer ./internal/retrieval ./internal/contextpack \
  -run '^$' -bench 'Benchmark(ScanScale|Index1000|Rank1000|Context1000)$' -benchtime=3x -benchmem
```

The benchmark generator creates 100 or 1,000 small Go files in packages of 20. Each file has a distinct session type and connection function. Dataset creation and initial index construction for ranking and context benchmarks happen outside the timed section. The incremental benchmark reuses an unchanged in-memory index and still scans directory metadata and reads manifests.

## Sample run

Windows amd64, Intel Core i5-12450H, Go 1.27.4, three iterations. These short measurements illustrate the workflow and should be repeated on the target machine.

| Operation | Time/op | Allocations/op |
| --- | ---: | ---: |
| Scan 100 files | 1.79 ms | 3,379 |
| Scan 1,000 files | 27.67 ms | 33,314 |
| Index 1,000 files, full | 116.59 ms | 168,831 |
| Index 1,000 files, incremental | 13.44 ms | 34,766 |
| Rank 1,000 files | 8.16 ms | 11,059 |
| Generate context, 1,000 files | 226.11 ms | 75,598 |

Real repositories vary in file size, filesystem latency, language mix and cache state. Use longer runs and representative projects for capacity planning.
