<p align="center">
    <img height="96" src="./docs/dep-tree.svg" alt="dep-tree logo"/>
    <img height="74" src="./docs/dep-tree-name.svg" alt="dep-tree"/>
</p>

<p align="center">
    <strong>Formally specify your software architecture, assert it deterministically, and visualize it in 3D.</strong>
</p>

<p align="center">
    A fast, single-binary tool for <strong>TypeScript/JS, Python, Rust, and Go</strong> that enforces closed-world component boundaries, stops architectural drift across humans and LLM coding agents, and renders your codebase as an interactive 3D force-directed graph.
</p>

<p align="center">
    <a href="https://github.com/gabotechs/dep-tree/releases"><img src="https://img.shields.io/github/v/release/gabotechs/dep-tree?color=%23e535ab" alt="Latest release"/></a>
    <a href="https://github.com/gabotechs/dep-tree/actions/workflows/test.yml"><img src="https://github.com/gabotechs/dep-tree/actions/workflows/test.yml/badge.svg" alt="CI"/></a>
    <a href="https://coveralls.io/github/gabotechs/dep-tree?branch=main"><img src="https://coveralls.io/repos/github/gabotechs/dep-tree/badge.svg?branch=main" alt="Coverage"/></a>
    <a href="./LICENSE"><img src="https://img.shields.io/github/license/gabotechs/dep-tree" alt="MIT License"/></a>
</p>

<p align="center">
    <img src="https://img.shields.io/badge/TypeScript-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript"/>
    <img src="https://img.shields.io/badge/JavaScript-F7DF1E?style=flat-square&logo=javascript&logoColor=black" alt="JavaScript"/>
    <img src="https://img.shields.io/badge/Python-3776AB?style=flat-square&logo=python&logoColor=white" alt="Python"/>
    <img src="https://img.shields.io/badge/Rust-000000?style=flat-square&logo=rust&logoColor=white" alt="Rust"/>
    <img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go"/>
</p>

---

Declare your components and allowed dependencies once in `.dep-tree.yml`:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/gabotechs/dep-tree/main/docs/schema.v1.json

check:
  entrypoints: [src/index.ts]

  components:
    api:
      description: HTTP handlers and routing
      in: src/api/**
      mayDependOn: [orders, billing]

    orders:
      description: Order lifecycle and fulfillment
      in: src/orders/**
      mayDependOn: [domain]
      warnDependOn:
        - to: domain/legacy
          reason: Migrate orders off internal legacy helpers

    billing:
      description: Invoices and payment processing
      in: src/billing/**
      mayDependOn: [domain]

    domain:
      description: Core business logic
      in: src/domain/**
      mayDependOn: [legacy]
      components:
        legacy:
          description: Private internal helpers scheduled for removal
          in: src/domain/legacy/**
          mayDependOn: []

    shared:
      description: Low-level utilities
      in: src/shared/**
      common: true
      mayDependOn: []
```

Run `dep-tree check` locally, in CI, or inside an AI agent's edit loop to get deterministic, file-level proof in milliseconds:

```text
$ dep-tree check
Warnings:
- [orders -> domain/legacy] src/orders/pricing.ts -> src/domain/legacy/tax.ts
  Migrate orders off internal legacy helpers

Error: Check failed, the following dependencies are not allowed:
- [orders -> billing] src/orders/checkout.ts -> src/billing/ledger.ts

unclassified files (do not belong to any component):
- src/scratch/quick-fix.ts

detected circular dependencies:
- src/orders/cart.ts -> src/orders/discounts.ts -> src/orders/cart.ts
```

## Why `dep-tree`?

Type checkers verify interfaces. Linters catch local bug patterns and code smells. Tests check behavior. **None of them stop architectural drift.**

In projects heavily assisted by **LLM coding agents** (Claude Code, Codex, Cursor), code generation is cheap; keeping modules decoupled is the bottleneck. Prose rules in `AGENTS.md` or `CLAUDE.md` are suggestions that degrade over long context windows; `dep-tree check` is a **deterministic verifier** that proves architectural invariants on every edit and PR.

## Install

```shell
brew install dep-tree                         # macOS & Linux
npm install -g @dep-tree/cli                  # or: npx @dep-tree/cli check
pip install python-dep-tree                   # PyPI
go install github.com/gabotechs/dep-tree@latest
```

## Quickstart

```shell
dep-tree init    # generate a starter .dep-tree.yml
dep-tree check   # assert your architecture locally or in CI
```

Try the 3D visualizer on any repo in 5 seconds with zero install:

```shell
npx @dep-tree/cli entropy src/index.ts
```

Using **Claude Code, Cursor, Codex**, or another coding agent? Install the bundled skill so agents read `.dep-tree.yml` and self-correct with `dep-tree check`:

```shell
npx skills add gabotechs/dep-tree
```

See `dep-tree`'s own specs for real-world examples: [`.dep-tree.yml`](./.dep-tree.yml) (Go) and [`web/.dep-tree.yml`](./web/.dep-tree.yml) (TypeScript).

## Inspect & Visualize

Beyond `dep-tree check`, `dep-tree` includes tools to audit coupling and visualize codebase structure:

- **`dep-tree explain '<from>' '<to>'`**: list exact `fileA -> fileB` imports between two globs (or audit a module's incoming/outgoing boundary with `-l` / `-r`).
- **`dep-tree tree <entrypoint>`**: navigate dependencies in an interactive terminal UI, or export `--json`.
- **`dep-tree entropy <entrypoint>`**: render your codebase as an interactive 3D force-directed graph in your browser, where decoupled modules separate into distinct clusters.

<p align="center">
    <img width="720" src="https://github.com/user-attachments/assets/a3cb7285-84b8-4ab3-9b1b-c557993608c1" alt="Interactive 3D entropy graph"/>
</p>

### Explore interactive 3D graphs of well-known projects

| TypeScript / JavaScript | Python | Rust | Go |
|-------------------------|--------|------|----|
| [React](https://dep-tree.s3.amazonaws.com/^0.28.0/facebook/react/packages/react-dom/index.js.html) | [LangChain](https://dep-tree.s3.amazonaws.com/^0.28.0/langchain-ai/langchain/libs/langchain_v1/langchain/**/*.py.html) | [Deno](https://dep-tree.s3.amazonaws.com/^0.28.0/denoland/deno/cli/lib.rs.html) | [TypeScript (tsc)](https://dep-tree.s3.amazonaws.com/^0.28.0/microsoft/TypeScript/tsc/cmd/tsc/main.go.html) |
| [Svelte](https://dep-tree.s3.amazonaws.com/^0.28.0/sveltejs/svelte/packages/svelte/src/compiler/index.js.html) | [PyTorch](https://dep-tree.s3.amazonaws.com/^0.28.0/pytorch/pytorch/torch/nn/__init__.py.html) | [Polars](https://dep-tree.s3.amazonaws.com/^0.28.0/pola-rs/polars/crates/polars-core/src/lib.rs.html) | [Docker buildx](https://dep-tree.s3.amazonaws.com/^0.28.0/docker/buildx/cmd/buildx/main.go.html) |
| [Vue](https://dep-tree.s3.amazonaws.com/^0.28.0/vuejs/vue/src/core/index.ts.html) | [TensorFlow](https://dep-tree.s3.amazonaws.com/^0.28.0/tensorflow/tensorflow/tensorflow/python/keras/models.py.html) | [Alacritty](https://dep-tree.s3.amazonaws.com/^0.28.0/alacritty/alacritty/alacritty/src/main.rs.html) | [Docker compose](https://dep-tree.s3.amazonaws.com/^0.28.0/docker/compose/cmd/main.go.html) |
| [Angular](https://dep-tree.s3.amazonaws.com/^0.28.0/angular/angular/packages/compiler/index.ts.html) | [FastAPI](https://dep-tree.s3.amazonaws.com/^0.28.0/tiangolo/fastapi/fastapi/__init__.py.html) | [Bevy (ECS)](https://dep-tree.s3.amazonaws.com/^0.28.0/bevyengine/bevy/crates/bevy_ecs/src/lib.rs.html) | [Kubernetes kubelet](https://dep-tree.s3.amazonaws.com/^0.28.0/kubernetes/kubernetes/cmd/kubelet/app/server.go.html) |
| [Storybook](https://dep-tree.s3.amazonaws.com/^0.28.0/storybookjs/storybook/code/addons/docs/src/blocks.ts.html) | [NumPy](https://dep-tree.s3.amazonaws.com/^0.28.0/numpy/numpy/numpy/__init__.py.html) | [Rocket](https://dep-tree.s3.amazonaws.com/^0.28.0/rwf2/Rocket/core/lib/src/lib.rs.html) | [Ollama](https://dep-tree.s3.amazonaws.com/^0.28.0/ollama/ollama/main.go.html) |
| [Three.js](https://dep-tree.s3.amazonaws.com/^0.28.0/mrdoob/three.js/src/Three.js.html) | [scikit-learn](https://dep-tree.s3.amazonaws.com/^0.28.0/scikit-learn/scikit-learn/sklearn/__init__.py.html) | [Axum](https://dep-tree.s3.amazonaws.com/^0.28.0/tokio-rs/axum/axum/src/lib.rs.html) | [Gin](https://dep-tree.s3.amazonaws.com/^0.28.0/gin-gonic/gin/*.go.html) |
| [Express](https://dep-tree.s3.amazonaws.com/^0.28.0/expressjs/express/lib/express.js.html) | [AudioCraft](https://dep-tree.s3.amazonaws.com/^0.28.0/facebookresearch/audiocraft/audiocraft/models/__init__.py.html) | [MusicGPT](https://dep-tree.s3.amazonaws.com/^0.28.0/gabotechs/MusicGPT/src/main.rs.html) | [Go crypto stdlib](https://dep-tree.s3.amazonaws.com/^0.28.0/golang/go/src/crypto/**/*.go.html) |
| [Material UI](https://dep-tree.s3.amazonaws.com/^0.28.0/mui/material-ui/packages/mui-material/src/index.js.html) | | | [Dep Tree](https://dep-tree.s3.amazonaws.com/^0.28.0/gabotechs/dep-tree/main.go.html) |
| [ESLint](https://dep-tree.s3.amazonaws.com/^0.28.0/eslint/eslint/lib/cli.js.html) | | | [CockroachDB SQL parser](https://dep-tree.s3.amazonaws.com/^0.28.0/cockroachdb/cockroach/pkg/sql/parser/parse.go.html) |
| [Prettier](https://dep-tree.s3.amazonaws.com/^0.28.0/prettier/prettier/index.js.html) | | | [go-ethereum](https://dep-tree.s3.amazonaws.com/^0.28.0/ethereum/go-ethereum/cmd/**/*.go.html) |

## Documentation

- [**Formal Architecture Spec (`docs/SPEC.md`)**](./docs/SPEC.md): closed-world invariants, component fields, nested encapsulation, `warnDependOn`, language settings, and full annotated YAML reference.
- [**Using with LLM Coding Agents (`docs/AGENTS.md`)**](./docs/AGENTS.md): proposer → verifier loop, bundled agent skill, `AGENTS.md` / `CLAUDE.md` snippet, CI gates, and polyglot repos.
- [**CLI Reference (`docs/CLI.md`)**](./docs/CLI.md): `init`, `check`, `explain`, `entropy`, `tree`, and global flags.
- [**3D Entropy Visualization (`docs/ENTROPY.md`)**](./docs/ENTROPY.md): force-directed graph guide, decoupled vs. coupled examples, and 30+ live open-source project graphs.
- [**Implementing New Languages (`docs/IMPLEMENTING_NEW_LANGUAGES.md`)**](./docs/IMPLEMENTING_NEW_LANGUAGES.md): hands-on guide to contributing a new language backend.
