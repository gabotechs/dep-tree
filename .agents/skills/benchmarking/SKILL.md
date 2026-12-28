---
name: benchmarking
description: Run, compare, and write Go benchmarks in dep-tree. Use when measuring performance, qualifying optimizations, or adding new benchmarks.
metadata:
  internal: true
---

# Benchmarking dep-tree

## Running & comparing

Always pass `-run='^$'` (skips unit tests, including network-dependent `TestTui`) and `-benchmem`:

```bash
# Inner loop: scope to the affected package and benchmark
go test -run='^$' -bench=BenchmarkParse -benchmem ./internal/python/python_grammar

# Full suite
go test -run='^$' -bench=. -benchmem ./internal/...
```

To qualify an optimization, capture before/after with `-count=6` and compare with `benchstat`:

```bash
go test -run='^$' -bench=<Pattern> -benchmem -count=6 ./internal/<pkg> > before.txt
# apply change
go test -run='^$' -bench=<Pattern> -benchmem -count=6 ./internal/<pkg> > after.txt
benchstat before.txt after.txt
```

## Writing benchmarks

- **Keep them offline and deterministic:** generate fixtures in `b.TempDir()` or use in-memory specs (e.g. `graph.TestParser` / `graph.MakeTestGraph`).
- **Watch out for global caches:** several packages cache results in package-level vars (`golang.NewFile`, `golang.PackagesInDir`, `rust.CachedRustFile`, `rust.MakeModTree`). For cold-path benchmarks, reset them inside `b.StopTimer()`/`b.StartTimer()` and restore originals in `b.Cleanup`.
- **Reset mutated state:** operations like `RemoveCyclesStartingFromNode` and `RemoveElementaryCycles` mutate the graph — rebuild the graph outside the timer each iteration.
- **Report throughput on parsers:** call `b.SetBytes(int64(len(src)))` so output includes `MB/s`.
- **Avoid exponential JSON graphs:** `RenderStructured` expands shared DAG nodes into a tree; use bounded-depth fixtures when benchmarking it.
