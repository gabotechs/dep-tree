---
name: release
description: Release dep-tree across GitHub, Homebrew, npm (@dep-tree/cli), and PyPI (python-dep-tree), or catch up lagging targets for an existing version. Use when releasing or publishing dep-tree.
metadata:
  internal: true
---

# Release `dep-tree`

Publish `dep-tree` from the current `main` checkout (only use a separate worktree if requested). Every step is idempotent: skip any target already at `v$VERSION`.

**On any error** (expired npm/PyPI/GitHub token, 2FA/OTP prompt, test failure, partial release): stop, show the exact error, ask the human to intervene (e.g. `npm login`, `--otp=<code>`, `poetry config pypi-token.pypi ...`), and retry that step. Never log or commit tokens.

## 1. Check state & pick version

Ensure `main` is clean and up to date (`git status`, `git pull --tags` — `goreleaser` requires a clean working tree), verify auth (`gh auth status` as `gabotechs`, `npm whoami`, and `POETRY_PYPI_TOKEN_PYPI` — source `~/.zshrc-custom` if set there), and inspect current live versions:

```bash
echo "dep-tree GH:        $(gh release list -R gabotechs/dep-tree --limit 1 --json tagName -q '.[0].tagName')"
echo "homebrew-taps:      $(gh api repos/gabotechs/homebrew-taps/commits?per_page=1 --jq '.[0].commit.message')"
echo "npm @dep-tree/cli:  $(curl -s https://registry.npmjs.org/@dep-tree/cli/latest | jq -r '.version')"
echo "PyPI:               $(curl -s https://pypi.org/pypi/python-dep-tree/json | jq -r '.info.version')"
```

- **New release:** inspect commits since the last tag (`git log --oneline $(git describe --tags --abbrev=0)..HEAD`) and propose the next semver version with a brief rationale:
  - **patch** (`0.x.Y`): bug fixes, internal refactors, CI/docs/tooling chores.
  - **minor** (`0.X.0`): new user-facing features, flags, language support, or notable UI/CLI additions.
  - **major** (`X.0.0`): breaking CLI, config, or behavior changes (note: while `0.x`, confirm with the human before bumping to `1.0.0`).
  Verify latest CI on `main` is green (`gh run list -b main --limit 3`).
- **Catch-up release:** target the existing `dep-tree` tag and skip already-published targets.

Show the target `VERSION` (without `v`) and which targets will be published. **Confirm with the human before mutating anything.**

## 2. Release `dep-tree` + Homebrew (`gabotechs/homebrew-taps`)

Skip if GitHub Release `v$VERSION` and `homebrew-taps` are already at `v$VERSION`.

```bash
sed "s/\"v[0-9]*\.[0-9]*\.[0-9]*\"/\"v${VERSION}\"/" cmd/root.go > cmd/_root.go && mv cmd/_root.go cmd/root.go
git add cmd/root.go && git commit -m "tag: v${VERSION}"
git tag "v${VERSION}"
git push origin main "v${VERSION}"
GITHUB_TOKEN="$(gh auth token)" goreleaser release --clean
```

Wait for `gh release view "v${VERSION}"` to confirm release archives are live before running wrapper steps (wrappers download binaries from this release).

## 3. Publish `node-dep-tree` (`@dep-tree/cli` on npm)

Skip `npm publish` if `curl -sf "https://registry.npmjs.org/@dep-tree/cli/${VERSION}" >/dev/null` succeeds.

```bash
rm -rf /tmp/dep-tree-release/node-dep-tree
gh repo clone gabotechs/node-dep-tree /tmp/dep-tree-release/node-dep-tree
cd /tmp/dep-tree-release/node-dep-tree
if [ "$(jq -r .version package.json)" != "$VERSION" ]; then
  jq ".version=\"$VERSION\"" package.json > _package.json && mv _package.json package.json
  git commit -am "bump: version $VERSION" && git push origin main
fi
npm install --no-package-lock && npm test
npm publish --access public
git tag "v${VERSION}" 2>/dev/null || true
git push origin "v${VERSION}"
gh release view "v${VERSION}" >/dev/null 2>&1 || gh release create "v${VERSION}" --generate-notes
```

If `npm publish` returns `EOTP`, ask the human either for a 6-digit TOTP code (`npm publish --access public --otp=<code>`) or to run `cd /tmp/dep-tree-release/node-dep-tree && npm publish --access public` in their terminal for browser passkey/WebAuthn 2FA.

## 4. Publish `python-dep-tree` (PyPI)

Skip `poetry publish` if `curl -sf "https://pypi.org/pypi/python-dep-tree/${VERSION}/json" >/dev/null` succeeds.

```bash
rm -rf /tmp/dep-tree-release/python-dep-tree
gh repo clone gabotechs/python-dep-tree /tmp/dep-tree-release/python-dep-tree
cd /tmp/dep-tree-release/python-dep-tree
sed "s/version = \".*\"/version = \"${VERSION}\"/" pyproject.toml > _pyproject.toml && mv _pyproject.toml pyproject.toml
sed "s/__version__ = '.*'/__version__ = '${VERSION}'/" dep_tree/main.py > dep_tree/_main.py && mv dep_tree/_main.py dep_tree/main.py
git diff --quiet || (git commit -am "bump: version $VERSION" && git push origin main)
poetry build
poetry publish
gh release view "v${VERSION}" >/dev/null 2>&1 || gh release create "v${VERSION}" --generate-notes
```

## 5. Clean up & verify

`rm -rf /tmp/dep-tree-release`, then verify all 4 targets are live (note: `/latest` and PyPI `/json` can be briefly CDN-cached right after publish; check `npm view @dep-tree/cli version` and `https://pypi.org/pypi/python-dep-tree/${VERSION}/json` if needed) and report the final table.
