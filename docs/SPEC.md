# Formal Architecture Specification (`.dep-tree.yml`)

`dep-tree` validates your codebase against a formal, machine-checked component specification declared in `.dep-tree.yml` (or `.dep-tree.yaml`).

## Config discovery & editor validation

`dep-tree` automatically discovers `.dep-tree.yml` (preferred) or `.dep-tree.yaml` walking upward from the working directory and stopping at `.git`. You can also pass an explicit config path with `-c` / `--config`.

Include the JSON Schema comment at the top of your config (or a top-level `$schema:` key) for IDE validation and autocompletion using [`docs/schema.v1.json`](./schema.v1.json):

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/gabotechs/dep-tree/main/docs/schema.v1.json
```

## Closed-world invariants

`dep-tree` enforces a **strict, closed-world** model and rejects unknown YAML fields:

1. **Exact-one file ownership:** When `check.components` is defined, every file reachable from `check.entrypoints` must match **exactly one** component. Unclassified files and overlapping components both fail `dep-tree check`.
2. **No stale components:** Every declared component must match **at least one** reachable file, so your spec stays in lockstep with refactors and deletions.
3. **Default-deny across components; always-allow inside a component:** Files within the same component may import each other freely. Cross-component imports are forbidden unless the target is listed in `mayDependOn`, listed in `warnDependOn`, or marked `common: true` within the caller's visibility scope.
4. **Explicit `mayDependOn` everywhere:** Every component must declare `mayDependOn` (use `[]` for leaf components). A target cannot appear in both `mayDependOn` and `warnDependOn`.
5. **Cycle detection:** Circular dependencies fail `dep-tree check` by default (`allowCircularDependencies: false`).
6. **Local imports only:** `dep-tree` tracks local project files and ignores external third-party packages.

## Component fields

| Field | Required | Description |
|-------|----------|-------------|
| `in` | Yes | A glob string or ordered list of `.gitignore`-style globs matching the files owned by this component. Prefix a pattern with `!` to exclude earlier matches (last match wins). |
| `mayDependOn` | Yes | List of components this component is allowed to import (`[]` for leaf components). |
| `description` | No | Human- and agent-readable summary of what this component owns. |
| `warnDependOn` | No | Legacy or discouraged dependencies that emit non-failing warnings to `stderr` instead of failing CI. Accepts bare names (`- legacy`) or `{ to, reason }` objects, and may reference private sub-components by path (`parent/child`). Unused entries automatically emit a cleanup warning. |
| `common` | No | When `true`, any component with visibility to this component (all components if top-level; components inside the parent's subtree if nested) may implicitly depend on it. Keep `common: true` limited to thin, foundational leaves (`mayDependOn: []`). |
| `components` | No | Nested private sub-components scoped to this parent's subtree. See [Nested encapsulation](#nested-encapsulation). |

### Nested encapsulation

Components can declare private sub-components under `components:`, providing Go `internal/`-style encapsulation in any supported language:

- **Visibility:** A nested component is only visible inside its parent's subtree. External components cannot list a nested sub-component in `mayDependOn` (validation fails).
- **Automatic file carve-out:** When a nested child's `in` glob matches files also matched by an ancestor, the deepest matching descendant automatically claims them, so no manual `!` exclusion is needed on the parent. If carving out leaves the parent with zero files, the parent fails as an empty component.
- **Migrating legacy leaks:** Unlike `mayDependOn`, `warnDependOn` may reference a private sub-component by path (e.g. `domain/legacy`) so you can track and burn down pre-existing boundary leaks without blocking CI.

### Incremental adoption with `warnDependOn`

When introducing `dep-tree` to an existing codebase:

- Put desired dependencies in `mayDependOn`.
- Record pre-existing unwanted edges in `warnDependOn` with a concrete `reason`.
- CI stays strict against all *new* violations while surfacing legacy coupling on every run.
- As soon as the last offending import for a `warnDependOn` entry is removed, `dep-tree check` emits a notice that the warning entry can be deleted.

## Top-level & language settings

| Key | Default | Description |
|-----|---------|-------------|
| `$schema` | none | Optional JSON Schema URL/path for editor validation. |
| `files` | all files | Ordered `.gitignore`-style globs controlling which files `dep-tree` sees across all commands. Leading `!` excludes earlier matches (last match wins). If the first pattern starts with `!`, matching starts from all files included. |
| `unwrapExports` | `false` | Trace barrel/proxy re-exports directly to the file declaring the symbol (`false` is usually cleaner for 3D entropy graphs; `true` can be helpful for CLI trees). |
| `check.entrypoints` | required for `check` | Entrypoint file(s) or globs relative to the config directory. |
| `check.allowCircularDependencies` | `false` | Allow circular dependencies. In Go, intra-package file cycles are idiomatic, so Go configs typically set this to `true` while strictly enforcing component boundaries. |
| `js.workspaces` | `true` | Resolve imports across `package.json` workspaces. |
| `js.tsConfigPaths` | `true` | Follow `tsconfig.json` `paths` aliases. |
| `js.excludeDynamicImports` | `false` | Skip dynamic `import()` calls before resolving their paths. Files also imported statically or via `require()` remain reachable. |
| `python.pythonPath` | `[]` | Additional import search directories, resolved relative to the config directory. |
| `python.excludeConditionalImports` | `false` | Ignore Python imports wrapped inside `if` or `try` blocks. |
| `rust` / `golang` | `{}` | Reserved language sections (no language-specific options currently). |

## Complete annotated example

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/gabotechs/dep-tree/main/docs/schema.v1.json

files:
  - 'src/**'
  - '!src/generated/**'
  - 'src/generated/keep.ts'

unwrapExports: false

check:
  entrypoints:
    - src/index.ts

  allowCircularDependencies: false

  components:
    app:
      description: Application entrypoint and top-level wiring
      in: src/index.ts
      mayDependOn:
        - products
        - domain

    products:
      description: Products feature module
      in: src/products/**
      mayDependOn:
        - domain
      warnDependOn:
        - to: domain/legacy
          reason: Migrate products off legacy domain helpers

    domain:
      description: Core business logic
      in: src/domain/**
      mayDependOn:
        - legacy
      components:
        legacy:
          description: Deprecated internal helpers scheduled for removal
          in: src/domain/legacy/**
          mayDependOn: []

    shared:
      description: Low-level shared utilities
      in:
        - src/helpers/**
        - src/utils/**
      common: true
      mayDependOn: []

js:
  workspaces: true
  tsConfigPaths: true
  excludeDynamicImports: false

python:
  pythonPath: []
  excludeConditionalImports: false

rust: {}
golang: {}
```

For real-world specs, see `dep-tree`'s own configs for its [Go backend](../.dep-tree.yml) and [TypeScript web app](../web/.dep-tree.yml).
