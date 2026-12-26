package js

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const workspacesTestDir = ".workspaces_test"

func TestNewWorkspaces(t *testing.T) {
	a := require.New(t)

	for _, entry := range []string{
		filepath.Join(workspacesTestDir, "nested", "c"),
		filepath.Join(workspacesTestDir, "a"),
		workspacesTestDir,
	} {
		result, err := NewWorkspaces(entry)
		a.NoError(err)
		a.NotNil(result)
		abs, _ := filepath.Abs(workspacesTestDir)

		a.Equal(map[string]*packageJson{
			"a":      {absPath: filepath.Join(abs, "a"), Name: "a"},
			"c":      {absPath: filepath.Join(abs, "nested", "c"), Name: "c"},
			"f":      {absPath: filepath.Join(abs, "r-nested", "1", "f"), Name: "f"},
			"g":      {absPath: filepath.Join(abs, "r-nested", "2", "3", "g"), Name: "g"},
			"h":      {absPath: filepath.Join(abs, "r-nested", "h"), Name: "h"},
			"@foo/k": {absPath: filepath.Join(abs, "foo", "k"), Name: "@foo/k"},
		}, result.ws)
	}
}

func TestNewWorkspaces_parses_packages(t *testing.T) {
	a := require.New(t)
	result, err := NewWorkspaces(filepath.Join(workspacesTestDir, "other"))
	a.NoError(err)
	abs, _ := filepath.Abs(workspacesTestDir)
	a.Equal(map[string]*packageJson{
		"foo": {absPath: filepath.Join(abs, "other", "foo"), Name: "foo"},
	}, result.ws)
}

func TestWorkspaces_ResolveFromWorkspaces(t *testing.T) {
	abs, _ := filepath.Abs(workspacesTestDir)

	tests := []struct {
		Name       string
		Unresolved string
		Resolved   string
		Error      string
	}{
		{
			Name:       "Basic",
			Unresolved: "a/src/a",
			Resolved:   filepath.Join(abs, "a", "src", "a.js"),
		},
		{
			Name:       `From npm org`,
			Unresolved: "@foo/k/src/k",
			Resolved:   filepath.Join(abs, "foo", "k", "src", "k.ts"),
		},
		{
			Name:       "Nested",
			Unresolved: "g/g",
			Resolved:   filepath.Join(abs, "r-nested", "2", "3", "g", "g.tsx"),
		},
		{
			Name:       "Index in source",
			Unresolved: "c",
			Resolved:   filepath.Join(abs, "nested", "c", "src", "index.ts"),
		},
		{
			Name:       "Index in root",
			Unresolved: "f",
			Resolved:   filepath.Join(abs, "r-nested", "1", "f", "index.jsx"),
		},
		{
			Name:       "No index",
			Unresolved: "h",
			Error:      "has no index file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)

			ws, err := NewWorkspaces(workspacesTestDir)
			a.NoError(err)
			a.NotNil(ws)
			result, err := ws.ResolveFromWorkspaces(tt.Unresolved)
			if tt.Error != "" {
				a.ErrorContains(err, tt.Error)
			} else {
				a.NoError(err)
				a.Equal(tt.Resolved, result)
			}
		})
	}
}

func TestWorkspaces_PnpmAndExportsAndSkipNodeModules(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"pnpm-workspace.yaml": "packages:\n  - 'packages/*'\n  - '!packages/ignored'\n",
		"packages/ui/package.json": `{
			"name": "@acme/ui",
			"exports": {
				".": {
					"import": "./src/entry.ts",
					"default": "./dist/entry.js"
				},
				"./button": "./src/components/button.tsx",
				"./icons/*": "./src/icons/*.ts"
			}
		}`,
		"packages/ui/src/entry.ts":              "",
		"packages/ui/src/components/button.tsx": "",
		"packages/ui/src/icons/arrow.ts":        "",
		"packages/unbuilt/package.json": `{
			"name": "@acme/unbuilt",
			"exports": {
				".": "./dist/index.js"
			}
		}`,
		"packages/unbuilt/src/index.ts":      "",
		"packages/ignored/package.json":      `{"name": "@acme/ignored"}`,
		"packages/ignored/src/index.ts":      "",
		"node_modules/fake-pkg/package.json": `{"name": "fake-pkg"}`,
		"node_modules/fake-pkg/index.js":     "",
	})

	ws, err := NewWorkspaces(filepath.Join(root, "packages", "ui"))
	require.NoError(t, err)
	require.NotNil(t, ws)

	// Ignored workspace and node_modules packages must not be registered.
	require.NotContains(t, ws.ws, "@acme/ignored")
	require.NotContains(t, ws.ws, "fake-pkg")

	rootEntry, err := ws.ResolveFromWorkspaces("@acme/ui")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "packages", "ui", "src", "entry.ts"), rootEntry)

	subpathEntry, err := ws.ResolveFromWorkspaces("@acme/ui/button")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "packages", "ui", "src", "components", "button.tsx"), subpathEntry)

	wildcardEntry, err := ws.ResolveFromWorkspaces("@acme/ui/icons/arrow")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "packages", "ui", "src", "icons", "arrow.ts"), wildcardEntry)

	// When exports points to unbuilt ./dist/index.js, fallback to src/index.ts.
	unbuiltEntry, err := ws.ResolveFromWorkspaces("@acme/unbuilt")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "packages", "unbuilt", "src", "index.ts"), unbuiltEntry)
}
