# 3D Entropy Visualization (`dep-tree entropy`)

`dep-tree entropy` builds your project's local file dependency graph starting from one or more entrypoints and renders it as an interactive 3D force-directed graph in your browser.

```shell
dep-tree entropy src/index.ts
# or pass multiple entrypoints / globs:
dep-tree entropy 'src/*'
```

Optional flags:

- `--render-path <path>`: save the self-contained HTML file to a specific path
- `--no-browser-open`: skip launching the browser automatically
- `--enable-gui`: show interactive rendering & physics controls

<p align="center">
    <img width="740" src="https://github.com/user-attachments/assets/a3cb7285-84b8-4ab3-9b1b-c557993608c1" alt="Interactive 3D entropy graph"/>
</p>

## Reading the graph

Each sphere is a local source file; edges represent imports between files (external third-party packages are ignored). Files attract what they import and repel everything else:

- A **well-decoupled codebase** naturally separates into distinct, cohesive clusters:

  <div>
      <img height="180px" src="https://github.com/user-attachments/assets/b0538753-bc2d-4217-94a6-5397f1fbeeac" alt="Decoupled codebase graph 1"/>
      <img height="180px" src="https://github.com/user-attachments/assets/e864bd1d-d20b-4a44-978b-b27dcfbcb684" alt="Decoupled codebase graph 2"/>
      <img height="180px" src="https://github.com/user-attachments/assets/680847f9-c481-4569-b33a-efb40ab3c4e9" alt="Decoupled codebase graph 3"/>
  </div>

- A **tightly coupled codebase** collapses into a dense, undifferentiated tangle:

  <div>
      <img height="180px" src="https://github.com/user-attachments/assets/2e708aaa-e330-4be5-9447-95a6a3b92691" alt="Coupled codebase graph 1"/>
      <img height="180px" src="https://github.com/user-attachments/assets/80b7b6bc-0b78-421d-aa93-c04b5a1a607a" alt="Coupled codebase graph 2"/>
      <img height="180px" src="https://github.com/user-attachments/assets/e03a1994-29c6-4aeb-b0a4-d8cd8fbae912" alt="Coupled codebase graph 3"/>
  </div>

See interactive 3D graphs of 30+ open-source projects in the [README](../README.md#explore-interactive-3d-graphs-of-well-known-projects).
