# CLI Reference

## Commands

### `dep-tree init` (alias: `dep-tree config`)

Generates a starter `.dep-tree.yml` formal architecture specification in the current directory if neither `.dep-tree.yml` nor `.dep-tree.yaml` exists yet.

```shell
dep-tree init
```

### `dep-tree check`

Deterministically asserts that the codebase matches the formal architecture specification in `.dep-tree.yml` (or `.dep-tree.yaml`).

```shell
dep-tree check
dep-tree check -c web/.dep-tree.yml
```

- Automatically discovers `.dep-tree.yml` / `.dep-tree.yaml` walking upward from the working directory (stopping at `.git`).
- Exits non-zero on disallowed cross-component imports, unclassified files, overlapping components, empty components, or circular dependencies (unless `allowCircularDependencies: true`).
- Prints `warnDependOn` matches (and unused warning entries) to `stderr` without failing.

See [`docs/SPEC.md`](./SPEC.md) for full `.dep-tree.yml` specification details.

### `dep-tree explain`

Lists exact `from -> to` file-level dependencies between two glob patterns. Useful when planning refactors, inspecting blast radius, resolving `dep-tree check` failures, or authoring a spec.

```shell
dep-tree explain 'src/products/**/*.go' 'src/orders/**/*.go'
```

Example output:

```text
src/products/books/book.go -> src/orders/renting.go
src/products/price.go -> src/orders/order_manager.go
src/products/storage.go -> src/orders/order_manager.go
```

> [!WARNING]
> Always wrap both glob patterns in single (`'...'`) or double (`"..."`) quotes so your shell does not expand globstars before passing them to `dep-tree explain`.

#### Flags

- `--overlap-left`, `-l`: When the left and right globs match overlapping files, keep them on the left only and discard them from the right. Useful for listing all **outgoing** dependencies of a module:

  ```shell
  dep-tree explain 'src/products/**/*.go' '**/*.go' --overlap-left
  ```

- `--overlap-right`, `-r`: Keep overlapping files on the right only and discard them from the left. Useful for listing all **incoming** dependents (blast radius) of a module:

  ```shell
  dep-tree explain '**/*.go' 'src/products/**/*.go' --overlap-right
  ```

### `dep-tree entropy`

Renders the local file dependency graph as an interactive 3D force-directed graph in your browser. (Also the default command when passing file paths directly to `dep-tree`.)

```shell
dep-tree entropy src/index.ts
dep-tree entropy 'src/*'
```

#### Flags

- `--render-path <path>`: Write the self-contained HTML output to a specific file path.
- `--no-browser-open`: Generate the HTML without opening a browser window.
- `--enable-gui`: Show an in-browser GUI panel for tweaking force/rendering parameters.

See [`docs/ENTROPY.md`](./ENTROPY.md) for visual examples and interactive graphs of well-known open-source projects.

### `dep-tree tree`

Renders the dependency tree starting from one or more entrypoints in an interactive terminal UI, or exports it as JSON.

```shell
dep-tree tree src/main.py
dep-tree tree src/main.py --json
```

#### Flags

- `--json`: Output the dependency tree in machine-readable JSON format.

#### Interactive TUI controls (press `h` at any time)

```text
j      -> move one step down
k      -> move one step up
Ctrl d -> move half page down
Ctrl u -> move half page up
Enter  -> focus the current node as the root
q      -> navigate back or quit
h      -> toggle help
```

## Global Flags

All commands (`check`, `explain`, `entropy`, `tree`) accept these persistent flags. When explicitly passed, CLI flags override values from `.dep-tree.yml` (and `--files` patterns are appended after config `files`):

| Flag | Default | Description |
|------|---------|-------------|
| `-c, --config <path>` | auto-discovered | Explicit path to `.dep-tree.yml` or `.dep-tree.yaml`. |
| `--files <pattern>` | none | Repeatable `.gitignore`-style glob filter (`!` excludes earlier matches). |
| `--unwrap-exports` | `false` | Trace re-exported symbols directly to the file where they are declared. |
| `--js-tsconfig-paths` | `true` | Follow `tsconfig.json` `paths` when resolving JS/TS imports. |
| `--js-workspaces` | `true` | Take `package.json` `workspaces` into account when resolving JS/TS imports. |
| `--js-exclude-dynamic-imports` | `false` | Skip JS/TS `import()` calls while keeping static imports and `require()` calls. |
| `--python-exclude-conditional-imports` | `false` | Exclude Python imports wrapped inside `if` or `try` blocks. |
