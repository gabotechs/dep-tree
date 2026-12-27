---
name: release
description: Cut and publish a new release of dep-tree across all distribution targets (GitHub Release, Homebrew tap, GitHub Action, npm @dep-tree/cli, and PyPI python-dep-tree), or catch up/resume lagging targets for an existing version. Use when releasing dep-tree, bumping versions, or publishing to npm, PyPI, Homebrew, or dep-tree-action.
---

# Release `dep-tree`

Interactive, resilient release workflow for `dep-tree` and its downstream wrappers. Replaces the former automated CI publishing pipelines so unexpected errors (expired tokens, 2FA/OTP, partial releases, network blips, test failures) are diagnosed and resolved with human intervention when needed.

## Targets

| Repo | Target | Version files |
| --- | --- | --- |
| `gabotechs/dep-tree` | GitHub Release (`goreleaser`) + `gabotechs/homebrew-taps` | `cmd/root.go` (`Version: "vX.Y.Z"`) |
| `gabotechs/dep-tree-action` | GitHub Release / Tag (`vX.Y.Z`) | `package.json` (`"version": "X.Y.Z"`) |
| `gabotechs/node-dep-tree` | npm `@dep-tree/cli` + GitHub Release (`vX.Y.Z`) | `package.json` (`"version": "X.Y.Z"`) |
| `gabotechs/python-dep-tree` | PyPI `python-dep-tree` + GitHub Release (`vX.Y.Z`) | `pyproject.toml` (`version = "X.Y.Z"`), `dep_tree/main.py` (`__version__ = 'X.Y.Z'`) |

## Core Rules

1. **Never disturb the user's working tree.** Always do release commits/builds in a clean temporary directory (`/tmp/dep-tree-release/`): a detached worktree for `dep-tree` from `origin/main`, and fresh clones of the downstream repos. Clean them up when done.
2. **Idempotent & resumable.** Before mutating or publishing any target, check whether the target version is already live there. Skip already-published steps cleanly so a partial release or a lagging target (e.g. npm behind GitHub) can be caught up without re-cutting a version.
3. **Never proceed to wrappers before the core GitHub Release is live.** `dep-tree-action`, `node-dep-tree`, and `python-dep-tree` all download release tarballs from `https://github.com/gabotechs/dep-tree/releases/download/v<VERSION>/...`.
4. **Never log, echo, or commit secrets/tokens.**
5. **Confirm before mutating.** Present the release plan and version table to the human and get explicit confirmation before tagging, pushing, or publishing.

---

## Step 0: Preflight Checks

Run these read-only checks first before touching any repo:

1. **Check required tools:**
   ```bash
   for cmd in git gh go goreleaser jq npm poetry python3 curl; do
     printf "%-12s %s\n" "$cmd:" "$(command -v "$cmd" 2>/dev/null || echo 'MISSING')"
   done
   ```
   If any required tool is missing for a target you plan to publish, ask the human to install it (or confirm skipping that target).

2. **Check authentication:**
   - GitHub: `gh auth status` — must be logged in as `gabotechs` with `repo` scope (needed for GitHub Releases, pushing, and `goreleaser` updating `gabotechs/homebrew-taps`).
   - npm: `npm whoami` — if not logged in or expired, flag it now and ask the human to run `npm login` (note: npm requires granular access tokens or interactive login with 2FA; classic tokens are revoked).
   - PyPI: verify Poetry has a token configured (`poetry config --list` or `POETRY_PYPI_TOKEN_PYPI` env var). If not configured, note it so the human can authenticate before Step 5.

3. **Check current live versions across all 5 targets:**
   ```bash
   echo "dep-tree GH:          $(gh release list -R gabotechs/dep-tree --limit 1 --json tagName -q '.[0].tagName')"
   echo "homebrew-taps:        $(gh api repos/gabotechs/homebrew-taps/commits?per_page=1 --jq '.[0].commit.message')"
   echo "dep-tree-action GH:   $(gh release list -R gabotechs/dep-tree-action --limit 1 --json tagName -q '.[0].tagName')"
   echo "npm @dep-tree/cli:    $(curl -s https://registry.npmjs.org/@dep-tree/cli/latest | jq -r '.version')"
   echo "PyPI python-dep-tree: $(curl -s https://pypi.org/pypi/python-dep-tree/json | jq -r '.info.version')"
   ```

4. **Prepare a clean workspace under `/tmp/dep-tree-release`:**
   ```bash
   WT_DIR="/tmp/dep-tree-release"
   REPO_ROOT="$(git rev-parse --show-toplevel)"
   rm -rf "$WT_DIR" && mkdir -p "$WT_DIR"
   git -C "$REPO_ROOT" fetch origin main --tags
   git -C "$REPO_ROOT" worktree add --detach "$WT_DIR/dep-tree" origin/main
   for repo in dep-tree-action node-dep-tree python-dep-tree; do
     gh repo clone "gabotechs/$repo" "$WT_DIR/$repo"
   done
   ```

---

## Step 1: Determine Target Version & Confirm Plan

1. In `$WT_DIR/dep-tree`, inspect unreleased commits on `origin/main`:
   ```bash
   LAST_TAG=$(git -C "$WT_DIR/dep-tree" describe --tags --abbrev=0)
   git -C "$WT_DIR/dep-tree" log --oneline "${LAST_TAG}..HEAD"
   ```
2. Determine `VERSION` (without leading `v`, e.g. `0.27.1`):
   - If there are unreleased commits and the user wants a new release, run `(cd "$WT_DIR/dep-tree" && .github/semver.sh)` to compute the next semver (`feat:` / `feat(...):` -> minor, `BREAKING CHANGE` -> major, otherwise patch). Allow the human to override the version.
   - If there are no new commits (or the user asked to catch up lagging targets like npm/PyPI), target `${LAST_TAG#v}` and mark already-published targets as **skip**.
3. Check CI status on `gabotechs/dep-tree` `main`:
   ```bash
   gh run list -R gabotechs/dep-tree -b main --limit 5
   ```
   If the latest `Test` run on `main` is failing or still running, inform the human before proceeding.
4. Show the human a clear summary:
   - Target version: `v<VERSION>`
   - Unreleased commits (if cutting a new version)
   - Per-target action (`publish` vs `skip (already at v<VERSION>)`)
   - Any missing auth/tools found in Step 0

   **Wait for human confirmation before proceeding.**

---

## Step 2: Release `gabotechs/dep-tree` + `gabotechs/homebrew-taps`

Skip this step if GitHub release `v<VERSION>` already exists on `gabotechs/dep-tree` with its release assets AND `gabotechs/homebrew-taps` is already at `v<VERSION>`.

1. **Bump `cmd/root.go` and tag (if tag `v<VERSION>` does not exist yet):**
   ```bash
   cd "$WT_DIR/dep-tree"
   git checkout -B main origin/main
   sed "s/\"v[0-9]*\.[0-9]*\.[0-9]*\"/\"v${VERSION}\"/" cmd/root.go > cmd/_root.go
   mv cmd/_root.go cmd/root.go
   git diff cmd/root.go   # verify ONLY the Version line changed
   git add cmd/root.go
   git commit -m "tag: v${VERSION}"
   git tag "v${VERSION}"
   git push origin main
   git push origin "v${VERSION}"
   ```

2. **Run GoReleaser (builds binaries, creates GitHub Release, updates `gabotechs/homebrew-taps`):**
   ```bash
   cd "$WT_DIR/dep-tree"
   GITHUB_TOKEN="$(gh auth token)" goreleaser release --clean
   ```

3. **Verify:**
   - `gh release view "v${VERSION}" -R gabotechs/dep-tree` shows the release and archives (`darwin`, `linux`, `windows`).
   - `gh api repos/gabotechs/homebrew-taps/commits?per_page=1 --jq '.[0].commit.message'` mentions `v${VERSION}`.

---

## Step 3: Release `gabotechs/dep-tree-action`

Skip if `gh release view "v${VERSION}" -R gabotechs/dep-tree-action` already succeeds.

```bash
cd "$WT_DIR/dep-tree-action"
if [ "$(jq -r .version package.json)" != "$VERSION" ]; then
  jq ".version=\"$VERSION\"" package.json > _package.json
  mv _package.json package.json
  git add package.json
  git commit -m "bump: version $VERSION"
  git push origin main
fi
if ! git rev-parse "v${VERSION}" >/dev/null 2>&1; then
  git tag "v${VERSION}"
  git push origin "v${VERSION}"
fi
gh release create "v${VERSION}" -R gabotechs/dep-tree-action --generate-notes
```

---

## Step 4: Test & Publish `gabotechs/node-dep-tree` (`@dep-tree/cli` on npm)

Skip npm publish if `curl -sf "https://registry.npmjs.org/@dep-tree/cli/${VERSION}" >/dev/null` already succeeds (still check whether git tag & GitHub Release `v<VERSION>` exist).

1. **Bump `package.json` (if needed):**
   ```bash
   cd "$WT_DIR/node-dep-tree"
   if [ "$(jq -r .version package.json)" != "$VERSION" ]; then
     jq ".version=\"$VERSION\"" package.json > _package.json
     mv _package.json package.json
     git add package.json
     git commit -m "bump: version $VERSION"
     git push origin main
   fi
   ```

2. **Test locally (verifies downloading & running `v<VERSION>` from GitHub Release):**
   ```bash
   cd "$WT_DIR/node-dep-tree"
   npm install --no-package-lock
   npm run postinstall
   npm test
   ```
   Verify `npm pack --dry-run` only includes `README.md`, `bin/dep-tree`, `install.js`, and `package.json` (never the downloaded `dep-tree` binary).

3. **Publish to npm:**
   ```bash
   cd "$WT_DIR/node-dep-tree"
   npm publish --access public
   ```
   - If npm asks for a 2FA OTP (`EOTP`), prompt the human for the one-time code and re-run with `npm publish --access public --otp=<code>`.
   - If npm returns `E404` / `E401` / `ENEEDAUTH`, stop and ask the human to re-authenticate (`npm login` or granular token with publish rights for `@dep-tree/cli`), then retry.

4. **Tag & create GitHub Release (if not already present):**
   ```bash
   cd "$WT_DIR/node-dep-tree"
   if ! git rev-parse "v${VERSION}" >/dev/null 2>&1; then
     git tag "v${VERSION}"
     git push origin "v${VERSION}"
   fi
   gh release view "v${VERSION}" -R gabotechs/node-dep-tree >/dev/null 2>&1 || \
     gh release create "v${VERSION}" -R gabotechs/node-dep-tree --generate-notes
   ```

---

## Step 5: Test & Publish `gabotechs/python-dep-tree` (PyPI)

Skip PyPI publish if `curl -sf "https://pypi.org/pypi/python-dep-tree/${VERSION}/json" >/dev/null` already succeeds (still check whether GitHub Release `v<VERSION>` exists).

1. **Bump `pyproject.toml` and `dep_tree/main.py` (if needed):**
   ```bash
   cd "$WT_DIR/python-dep-tree"
   sed "s/version = \".*\"/version = \"${VERSION}\"/" pyproject.toml > _pyproject.toml
   mv _pyproject.toml pyproject.toml
   sed "s/__version__ = '.*'/__version__ = '${VERSION}'/" dep_tree/main.py > dep_tree/_main.py
   mv dep_tree/_main.py dep_tree/main.py
   if ! git diff --quiet; then
     git diff   # verify only version lines changed
     git add pyproject.toml dep_tree/main.py
     git commit -m "bump: version $VERSION"
     git push origin main
   fi
   ```

2. **Build & smoke-test in an isolated venv (verifies wheel & binary download):**
   ```bash
   cd "$WT_DIR/python-dep-tree"
   rm -rf dist
   poetry build
   python3 -m venv /tmp/dep-tree-py-smoke
   /tmp/dep-tree-py-smoke/bin/pip install --force-reinstall dist/*.whl
   /tmp/dep-tree-py-smoke/bin/dep-tree --version
   /tmp/dep-tree-py-smoke/bin/dep-tree -h
   rm -rf /tmp/dep-tree-py-smoke
   ```

3. **Publish to PyPI:**
   ```bash
   cd "$WT_DIR/python-dep-tree"
   poetry publish
   ```
   - If `poetry publish` fails with authentication error (`403`), prompt the human to configure their PyPI token (`poetry config pypi-token.pypi <token>`) or set `POETRY_PYPI_TOKEN_PYPI`, then retry.

4. **Create GitHub Release (creates tag `v<VERSION>` automatically if missing):**
   ```bash
   gh release view "v${VERSION}" -R gabotechs/python-dep-tree >/dev/null 2>&1 || \
     gh release create "v${VERSION}" -R gabotechs/python-dep-tree --generate-notes
   ```

---

## Step 6: Cleanup & Final Verification

1. **Remove temporary workspace:**
   ```bash
   git -C "$REPO_ROOT" worktree remove --force "$WT_DIR/dep-tree" 2>/dev/null || true
   rm -rf "$WT_DIR"
   ```

2. **Re-run the live version check across all 5 targets** (same commands as Step 0.3) and report a final summary table showing every target is at `v<VERSION>` (or clearly noting any target skipped/deferred by the human).

---

## Error Recovery & Human Intervention Playbook

When any step fails, **do not silently skip it or leave broken state**:

- **Auth / 2FA / Token errors** (`npm` E404/E401/EOTP, PyPI 403, GitHub 401/403): Explain the exact error, tell the human what command to run or what credential is needed, wait for confirmation, and retry just the failed step.
- **Duplicate tag or release (`already exists` / HTTP 422)**: Inspect the existing tag/release (`git rev-parse`, `gh release view`) to confirm it points to the intended commit and has valid assets; if so, continue to the next step rather than failing.
- **GoReleaser failure mid-run**: Check whether a partial GitHub Release was created (`gh release view v<VERSION> -R gabotechs/dep-tree`). If assets are incomplete, ask the human before deleting the draft/partial release and re-running `goreleaser release --clean`.
- **Wrapper smoke-test failure**: Inspect the downloaded asset URL and error output (common cause: GoReleaser asset naming mismatch or GitHub Release not yet propagated). Fix or consult the human before publishing to npm/PyPI.
- **Push rejected (non-fast-forward)**: Fetch `origin/main`, inspect the unexpected commits, and ask the human before rebasing or retrying.
