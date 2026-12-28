# Using `dep-tree` with LLM Coding Agents

LLM coding agents (Claude Code, Codex, Cursor, and autonomous loops) excel at local implementation, but they optimize for the immediate task rather than global modularity. Prose instructions in `AGENTS.md` or `CLAUDE.md` degrade over long context windows and get bypassed under pressure.

`dep-tree` puts a **deterministic architectural verifier** directly inside the agent's feedback loop:

```text
Agent reads .dep-tree.yml ──► Agent edits code ──► dep-tree check (deterministic gate)
                                     ▲                        │
                                     └─── exact edge error ───┘ (self-corrects)
```

## 1. Use `.dep-tree.yml` as the authoritative architectural map

Because `dep-tree` enforces a closed-world model (every reachable file must belong to a component and every component must match real files), `.dep-tree.yml` cannot silently drift out of date like Markdown architecture docs. Concise `description` fields on each component give agents an accurate, low-token map of the entire repository before they write a single line of code.

## 2. Install or reference the bundled agent skill

This repository ships with a dedicated agent skill at [`skills/dep-tree/SKILL.md`](../skills/dep-tree/SKILL.md). Install it into Claude Code, Cursor, Codex, and other compatible agents with one command:

```shell
npx skills add gabotechs/dep-tree
# or install globally across all your repositories:
npx skills add gabotechs/dep-tree --global
```

The skill teaches coding agents how to:

- Read `.dep-tree.yml` before editing to understand component boundaries.
- Place new files in the right component and only add allowed imports.
- Run `dep-tree check` after edits and fix boundary or cycle violations in code.
- Use `dep-tree explain` to inspect outgoing dependencies and incoming blast radius before refactoring.
- **Never weaken `.dep-tree.yml`** (widening `mayDependOn`, adding `warnDependOn`, or excluding files) just to make a check pass.

## 3. Add a guardrail section to `AGENTS.md` / `CLAUDE.md`

```markdown
## Architecture
- `.dep-tree.yml` is the authoritative formal specification of this project's component boundaries.
- Run `dep-tree check` after adding files or changing imports and fix any boundary or cycle violations in code.
- Never widen `mayDependOn`, add `warnDependOn`, or exclude files in `.dep-tree.yml` unless explicitly asked to change the architecture.
- Use `dep-tree explain '<from-glob>' '<to-glob>'` to inspect cross-module dependencies before refactoring.
```

## 4. Enforce in CI (and optional hooks)

Add `dep-tree check` to CI so architectural invariants are verified deterministically on every PR regardless of who (human or agent) wrote the diff:

```yaml
- name: Verify architecture boundaries
  run: npx @dep-tree/cli check
```

You can also wire `dep-tree check` into pre-commit hooks or post-edit agent hooks so violations are caught immediately in the same turn.

## 5. Polyglot repositories

Each `dep-tree check` invocation infers a single language from `check.entrypoints`. In multi-language repos, colocate one config per language subproject and run `dep-tree check -c <path>` for each:

```shell
dep-tree check
dep-tree check -c web/.dep-tree.yml
```

`dep-tree` dogfoods this exact setup across its [Go backend](../.dep-tree.yml) and [TypeScript/React web app](../web/.dep-tree.yml).

## 6. Bootstrapping a spec on an existing codebase

You can have your coding agent author the initial `.dep-tree.yml` for an existing repository:

1. Run `dep-tree init` (or create `.dep-tree.yml` directly).
2. Partition the codebase into cohesive components with concise `description`s, keeping `common: true` limited to thin foundational leaves (`mayDependOn: []`).
3. Run `dep-tree check` iteratively to surface unclassified files, overlaps, and existing cross-component edges, using `dep-tree explain` to inspect unexpected imports.
4. Put pre-existing unwanted coupling in `warnDependOn` with a concrete `reason` instead of hiding it in `mayDependOn`. CI stays strict against new violations while making tech debt visible and trackable.
