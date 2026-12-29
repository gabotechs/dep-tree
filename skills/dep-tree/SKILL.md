---
name: dep-tree
description: Assert and verify project architecture against a formal dep-tree specification (.dep-tree.yml / .dep-tree.yaml), and inspect module dependencies with dep-tree explain. Use when working in a repo with a dep-tree config, verifying changes with dep-tree check, fixing boundary or cycle violations, inspecting coupling between modules, or authoring an architecture spec.
---

# Working with `dep-tree`

`dep-tree` asserts a project's architecture in a formal, machine-checked specification (`.dep-tree.yml` or `.dep-tree.yaml`) for **JS/TS, Python, Rust, and Go**. It tracks local file-to-file imports (ignoring external third-party packages) and verifies that the codebase matches its declared component boundaries.

As an agent, use `dep-tree` to:
1. **Respect the architectural constraints** documented in the formal spec before and while editing code.
2. **Verify with `dep-tree check`** during and after modifications that the changed code still adheres to those boundaries.
3. **Inspect coupling with `dep-tree explain`** to trace exact file-to-file dependencies between modules when planning refactors, fixing boundary violations, or authoring a spec.

If `dep-tree` is not installed (`dep-tree --version`), install via `brew install dep-tree`, `npm i -g @dep-tree/cli` (or `npx @dep-tree/cli`), or `pip install python-dep-tree`.

## Agent workflow

### 1. Read the spec before making changes

Check for `.dep-tree.yml` or `.dep-tree.yaml` in the repo root and in language subprojects (e.g. `web/.dep-tree.yml`). Treat `check.components` — its `description`s, `in` paths, `mayDependOn`, `warnDependOn`, and `common` flags — as the project's authoritative architectural map.

### 2. Stay within the boundaries while editing

- Place new files inside the appropriate component's paths.
- Only add imports allowed by the component's `mayDependOn` (or targeting a `common: true` component).
- **Do not weaken the spec to make a check pass.** Never widen `mayDependOn`, add `warnDependOn`, or exclude files via `files` unless the user explicitly asks for an architectural change or you are adding a genuinely new component.

### 3. Verify with `dep-tree check`

Run `dep-tree check` after modifying imports, moving files, or adding files (and once per colocated config in polyglot repos):

```bash
dep-tree check
dep-tree check -c web/.dep-tree.yml
```

- Automatically discovers `.dep-tree.yml` (preferred) or `.dep-tree.yaml` walking upward from the working directory, stopping at `.git`.
- Exits non-zero on disallowed cross-component imports, circular dependencies (unless allowed), unassigned files, overlapping components, or empty components.
- Prints `warnDependOn` matches to `stderr` without failing.

### 4. Resolve check failures

- **Disallowed dependency (`[a -> b] fileA -> fileB`)**: refactor the code — invert the dependency, go through an allowed component, or move shared code to an allowed/`common` component.
- **Unassigned file**: check whether the file belongs in an existing component's directory before modifying `in`.
- **Overlapping components**: a file matched two components; narrow the broader component's `in` with a `!` exclusion pattern.
- **Empty component**: a declared component matched zero reachable files; remove the stale entry or fix its `in` glob.
- **Circular dependency**: break the import cycle (unless `allowCircularDependencies: true` is intentionally enabled, e.g. for intra-package Go file cycles).

## Inspecting dependencies with `dep-tree explain`

Use `dep-tree explain` to list exact `from -> to` file dependencies between two glob patterns without grepping imports by hand. **Always quote both globs** so the shell does not expand them into more than two arguments:

```bash
# Direct dependencies from orders to billing
dep-tree explain 'src/orders/**/*.ts' 'src/billing/**/*.ts'

# Outgoing dependencies: files outside src/orders that src/orders imports
dep-tree explain 'src/orders/**/*.ts' 'src/**/*.ts' --overlap-left

# Incoming dependents (blast radius): files outside src/orders that import it
dep-tree explain 'src/**/*.ts' 'src/orders/**/*.ts' --overlap-right
```

- `--overlap-left` (`-l`): keeps overlapping files on the left only (useful for auditing what a module depends on).
- `--overlap-right` (`-r`): keeps overlapping files on the right only (useful for auditing what depends on a module before refactoring or extracting it).
- Honors `.dep-tree.yml` settings (`files`, `unwrapExports`, language config) and global flags (`-c`, `--files`, `--unwrap-exports`).

## Formal specification (`.dep-tree.yml` / `.dep-tree.yaml`)

`dep-tree` enforces a **strict, closed-world** component model and rejects unknown YAML fields. Include the `# yaml-language-server: $schema=...` header (or an optional top-level `$schema` key) for IDE validation and autocompletion.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/gabotechs/dep-tree/main/docs/schema.v1.json

# Optional: ordered .gitignore-style globs controlling which files dep-tree sees.
# Omit to include all files. Leading `!` excludes earlier matches (last match wins).
# If the first pattern starts with `!`, matching starts from all files included.
files:
  - 'src/**'
  - '!src/generated/**'
  - 'src/generated/keep.ts'

unwrapExports: false

check:
  # Required. Entrypoints relative to the config directory; supports globs.
  entrypoints:
    - src/index.ts

  # Default false. In Go, intra-package file cycles are normal, so Go configs
  # typically set this to true while strictly enforcing component boundaries.
  allowCircularDependencies: false

  components:
    app:
      description: Application entrypoint and top-level wiring
      in: src/index.ts                # string or ordered list of globs (supports `!`)
      mayDependOn: [orders, domain]   # required on every component (`[]` for leaves)

    orders:
      description: Order workflow
      in: src/orders/**
      mayDependOn: [domain]
      # Non-failing warnings for known legacy coupling being migrated away.
      # Unlike mayDependOn, warnDependOn may reference private sub-components by path.
      warnDependOn:
        - to: domain/legacy           # or bare string `- domain/legacy`
          reason: Migrate orders off internal legacy helpers

    domain:
      description: Core business logic
      in: src/domain/**               # nested children carve out matching files automatically
      mayDependOn: [legacy]
      # Nested sub-components are private to their parent's subtree (like Go's internal/).
      components:
        legacy:
          description: Deprecated internal helpers scheduled for removal
          in: src/domain/legacy/**
          mayDependOn: []

    shared:
      description: Low-level shared utilities
      in: [src/utils/**, src/helpers/**]
      common: true                    # implicitly importable within its visibility scope
      mayDependOn: []

# Optional language settings:
js:
  workspaces: true
  tsConfigPaths: true
  excludeDynamicImports: false
python:
  pythonPath: []                      # dirs resolved relative to config dir
  excludeConditionalImports: false
```

### Spec invariants

1. **Exact-one ownership** (when `components` is non-empty): every file reachable from `entrypoints` must match **exactly one** component, and every component must match **at least one** reachable file. When a nested child's `in` matches files also matched by an ancestor, the deepest matching descendant claims them (if that leaves the ancestor with zero files, the ancestor fails as empty).
2. **Default-deny across components; always-allow within a component.** Cross-component imports are allowed only if the target is listed in `mayDependOn`, listed in `warnDependOn`, or marked `common: true` within the caller's visibility scope.
3. **Nested encapsulation (Go `internal/` semantics):** Components may nest private sub-components under `components:`. A nested component is only visible within its parent's subtree — `mayDependOn` outside that subtree fails validation, while `warnDependOn` may reference it by path (`parent/child`) to track legacy boundary leaks. Every nested component must still declare `in` and `mayDependOn`.
4. **Explicit `mayDependOn` everywhere**: required on every component (`[]` for leaves). A target cannot appear in both `mayDependOn` and `warnDependOn`.
5. **One language per config**: `dep-tree` infers a single language per invocation from `entrypoints`. In polyglot repos, colocate separate configs (e.g. `.dep-tree.yml` + `web/.dep-tree.yml`) and run `dep-tree check -c <path>` for each.
6. **No legacy keys**: `exclude`, `only`, `--exclude`, `--only`, `check.allow`, `check.deny`, and `check.aliases` were removed and fail strict YAML parsing.

## Authoring or updating a spec

When asked to bootstrap `.dep-tree.yml` for a repository or evolve an existing one:

1. Generate a starter template with `dep-tree config` (alias `init`) or write `.dep-tree.yml` directly (one config per language/subproject).
2. Partition the codebase into cohesive components with concise `description`s. Keep `common: true` limited to thin, foundational leaves (`mayDependOn: []`) so it does not become a bypass.
3. Run `dep-tree check` iteratively to surface unassigned files, overlaps, and existing cross-component edges, using `dep-tree explain` where needed to trace specific cross-module imports.
4. Record pre-existing unwanted coupling in `warnDependOn` with a concrete `reason` instead of hiding it in `mayDependOn` — CI stays strict against new violations while making tech debt visible.

## Useful global flags (`check` and `explain`)

- `-c, --config <path>`: explicit config file path.
- `--files <pattern>` (repeatable): ordered `.gitignore`-style glob filter appended after config `files`.
- `--unwrap-exports`: trace barrel/proxy re-exports to the file declaring the symbol.
- `--js-tsconfig-paths`, `--js-workspaces`, `--js-exclude-dynamic-imports`, `--python-exclude-conditional-imports`: override language booleans from the config file.
