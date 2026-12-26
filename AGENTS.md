# AGENTS.md

Lean notes on repo layout, verification, and non-obvious quirks.

## Architecture

- Go CLI (`cmd/`, `internal/`) supporting 4 languages: JS/TS (`internal/js`), Python (`internal/python`), Rust (`internal/rust`), and Go (`internal/go`).
- Releases build static cross-platform binaries with `CGO_ENABLED=0` (`.goreleaser.yaml`) — keep language backends pure Go.
- The 3D `entropy` visualizer lives in `web/` (React + Three.js + `react-force-graph-3d`) and compiles to a single inlined HTML file embedded into the Go binary at `internal/entropy/generated/index.html`.

## Verification

- **Go unit tests (fast, offline):** run package tests excluding `internal/tui`, e.g. `go test ./cmd/... ./internal/js/... ./internal/python/... ./internal/rust/... ./internal/go/...`
- **`internal/tui` tests:** `TestTui` clones pinned external GitHub repos into `/tmp/dep-tree-tests` on first run (network-dependent).
- **Go lint:** uses `golangci-lint` v2 (`.golangci.yml`, pinned in `.github/workflows/test-tag.yml`). Keep it compatible with `go.mod`'s Go version.
- **Web app:**
  ```bash
  cd web && npm run lint && npm run test && npm run build
  ```
- **Web runtime smoke check:** `tsc`, `vitest`, and `vite build` do **not** catch Three.js / WebGL runtime crashes. After changing `web/` or its dependencies, render a real graph (`go run . entropy main.go --no-browser-open --render-path /tmp/out.html`) and verify it in a browser / headless Chrome with zero console errors.

## Quirks & Gotchas

- **Rebuild the embedded HTML after `web/` changes:** `cd web && npm run build` writes directly to `internal/entropy/generated/index.html`. If `internal/entropy/graph.go` types change, regenerate `web/src/types.ts` via `cd web && npm run generate` (`tygo`).
- **Three.js & `react-force-graph-3d` version coupling (`web/package.json`):**
  - `three` must dedupe to a **single** version across `web`, `3d-force-graph`, `three-forcegraph`, and `three-render-objects` (`npm ls three`). Multiple bundled instances crash at runtime.
  - `three-forcegraph@1.44.x` has an upstream bug in `d3ReheatSimulation()` (`state.resetCountdown is not a function`), which `web/src/App.tsx` calls on mount. `web/package.json` pins `react-force-graph-3d` and uses `overrides` (`3d-force-graph: 1.80.3`, `three-forcegraph: 1.43.7`) to avoid it — re-test in a browser before lifting those pins.
- **`participle/v2` grammar tags fail `go vet`:** `internal/*/*_grammar/` and `internal/dummy/` use participle struct tags and unkeyed `lexer.SimpleRule` literals (`//nolint:govet` is intentional).
- **Golden tests:** several test suites (`cmd/`, `internal/tui/`, etc.) use `utils.GoldenTest` against checked-in `.txt` fixtures.
