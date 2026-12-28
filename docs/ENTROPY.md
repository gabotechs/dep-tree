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

<!-- TODO: replace with GitHub issue asset URL for demo.gif -->
<p align="center">
    <img width="740" src="TODO_DEMO_GIF_URL" alt="Interactive 3D entropy graph"/>
</p>

## Reading the graph

Each sphere is a local source file; edges represent imports between files (external third-party packages are ignored). Files attract what they import and repel everything else:

- A **well-decoupled codebase** naturally separates into distinct, cohesive clusters:

  <!-- TODO: replace with GitHub issue asset URLs for decoupled-code-base{,-2,-3}.png -->
  <div>
      <img height="180px" src="TODO_DECOUPLED_1_URL" alt="Decoupled codebase graph 1"/>
      <img height="180px" src="TODO_DECOUPLED_2_URL" alt="Decoupled codebase graph 2"/>
      <img height="180px" src="TODO_DECOUPLED_3_URL" alt="Decoupled codebase graph 3"/>
  </div>

- A **tightly coupled codebase** collapses into a dense, undifferentiated tangle:

  <!-- TODO: replace with GitHub issue asset URLs for coupled-code-base{,-2,-3}.png -->
  <div>
      <img height="180px" src="TODO_COUPLED_1_URL" alt="Coupled codebase graph 1"/>
      <img height="180px" src="TODO_COUPLED_2_URL" alt="Coupled codebase graph 2"/>
      <img height="180px" src="TODO_COUPLED_3_URL" alt="Coupled codebase graph 3"/>
  </div>

See interactive 3D graphs of 30+ open-source projects in the [README](../README.md#explore-interactive-3d-graphs-of-well-known-projects).
