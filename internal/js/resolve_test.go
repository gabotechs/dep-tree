package js

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const resolverTestFolder = ".resolve_test"

func TestParser_ResolvePath(t *testing.T) {
	absPath, _ := filepath.Abs(resolverTestFolder)

	tests := []struct {
		Name          string
		Unresolved    string
		Cwd           string
		Resolved      string
		ExpectedError string
	}{
		{
			Name:       "from relative",
			Cwd:        filepath.Join(resolverTestFolder, "src", "utils"),
			Unresolved: "../foo",
			Resolved:   filepath.Join(absPath, "src", "foo.ts"),
		},
		{
			Name:       "from baseUrl",
			Cwd:        filepath.Join(resolverTestFolder, "src"),
			Unresolved: "foo",
			Resolved:   filepath.Join(absPath, "src", "foo.ts"),
		},
		{
			Name:       "from paths override",
			Cwd:        filepath.Join(resolverTestFolder, "src"),
			Unresolved: "@utils/sum",
			Resolved:   filepath.Join(absPath, "src", "utils", "sum.ts"),
		},
		{
			Name:       "from paths override with glob pattern",
			Cwd:        filepath.Join(resolverTestFolder, "src"),
			Unresolved: "@/helpers/diff",
			Resolved:   filepath.Join(absPath, "src", "helpers", "diff.ts"),
		},
		{
			Name:       "from package.json in folder",
			Cwd:        filepath.Join(resolverTestFolder, "src"),
			Unresolved: "./module",
			Resolved:   filepath.Join(absPath, "src", "module", "main.ts"),
		},
		{
			Name:          "Does not resolve invalid relative import",
			Cwd:           filepath.Join(resolverTestFolder, "src", "utils"),
			Unresolved:    "./foo",
			ExpectedError: "could not perform relative import for './foo' because the file or dir was not found",
		},
		{
			Name:       "Does not resolve invalid import",
			Cwd:        resolverTestFolder,
			Unresolved: "react",
		},
		{
			Name:       "Does not resolve invalid relative import",
			Cwd:        resolverTestFolder,
			Unresolved: filepath.Join("src", "utils", "foo"),
		},
		{
			Name:          "Does not resolve invalid path override import",
			Cwd:           filepath.Join(resolverTestFolder, "src"),
			Unresolved:    "@/helpers/bar",
			ExpectedError: "import '@/helpers/bar' was matched to path '.resolve_test/src/helpers/bar' in tscofing's paths option, but the resolved path did not match an existing file",
		},
		{
			Name:          "Empty name does not panic",
			Unresolved:    "",
			ExpectedError: "import path cannot be empty",
		},
		{
			Name:          "One dot path does not panic",
			Unresolved:    ".",
			ExpectedError: "could not perform relative import for '.'",
		},
		{
			Name:          "Two dot path works",
			Unresolved:    "..",
			Cwd:           resolverTestFolder,
			ExpectedError: "could not perform relative import for '..'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			_lang, err := MakeJsLanguage(nil)
			a.NoError(err)
			lang := _lang.(*Language)
			resolved, err := lang.ResolvePath(tt.Unresolved, tt.Cwd)
			if tt.ExpectedError != "" {
				a.ErrorContains(err, tt.ExpectedError)
			} else {
				a.NoError(err)
				a.Equal(tt.Resolved, resolved)
			}
		})
	}
}

func writeTestFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o600))
	}
}

func TestParser_ResolveModernExtensionsAndRelativeDot(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"package.json":   `{"name": "app", "type": "module"}`,
		"src/index.ts":   "",
		"src/a.ts":       "",
		"src/b.tsx":      "",
		"src/c.mts":      "",
		"src/d.cts":      "",
		"src/styles.css": "",
	})
	srcDir := filepath.Join(root, "src")

	tests := []struct {
		Name       string
		Unresolved string
		Expected   string
		ExpectErr  bool
	}{
		{Name: "single dot resolves index.ts", Unresolved: ".", Expected: filepath.Join(srcDir, "index.ts")},
		{Name: "esm .js resolves .ts", Unresolved: "./a.js", Expected: filepath.Join(srcDir, "a.ts")},
		{Name: "esm .jsx resolves .tsx", Unresolved: "./b.jsx", Expected: filepath.Join(srcDir, "b.tsx")},
		{Name: "esm .mjs resolves .mts", Unresolved: "./c.mjs", Expected: filepath.Join(srcDir, "c.mts")},
		{Name: "esm .cjs resolves .cts", Unresolved: "./d.cjs", Expected: filepath.Join(srcDir, "d.cts")},
		{Name: "direct .mts import", Unresolved: "./c.mts", Expected: filepath.Join(srcDir, "c.mts")},
		{Name: "extensionless .mts import", Unresolved: "./c", Expected: filepath.Join(srcDir, "c.mts")},
		{Name: "non-js asset is not resolved", Unresolved: "./styles.css", ExpectErr: true},
	}

	lang := &Language{}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			resolved, err := lang.ResolvePath(tt.Unresolved, srcDir)
			if tt.ExpectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.Expected, resolved)
			}
		})
	}
}

func TestParser_ResolveFileBeforeFolder(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"package.json":                `{"name": "root", "workspaces": ["packages/*"]}`,
		"tsconfig.json":               `{"compilerOptions": {"paths": {"@/*": ["./src/*"]}}}`,
		"src.ts":                      "",
		"src/index.ts":                "",
		"src/labs.tsx":                "",
		"src/labs/flags.tsx":          "",
		"src/utils.ts":                "",
		"src/utils/index.ts":          "",
		"src/only/index.ts":           "",
		"src/only/child.ts":           "",
		"packages/ui/package.json":    `{"name": "ui"}`,
		"packages/ui/src.ts":          "",
		"packages/ui/src/index.ts":    "",
		"packages/ui/button.ts":       "",
		"packages/ui/button/style.ts": "",
	})
	srcDir := filepath.Join(root, "src")

	tests := []struct {
		Name       string
		Unresolved string
		Dir        string
		Expected   string
	}{
		{Name: "folder without index", Unresolved: "./labs", Dir: srcDir, Expected: "src/labs.tsx"},
		{Name: "folder with index", Unresolved: "./utils", Dir: srcDir, Expected: "src/utils.ts"},
		{Name: "trailing slash is the folder", Unresolved: "./utils/", Dir: srcDir, Expected: "src/utils/index.ts"},
		{Name: "no file with that name", Unresolved: "./only", Dir: srcDir, Expected: "src/only/index.ts"},
		{Name: "single dot is the folder", Unresolved: ".", Dir: srcDir, Expected: "src/index.ts"},
		{Name: "double dot is the folder", Unresolved: "..", Dir: filepath.Join(srcDir, "only"), Expected: "src/index.ts"},
		{Name: "nested double dot is the folder", Unresolved: "../..", Dir: filepath.Join(srcDir, "only", "deep"), Expected: "src/index.ts"},
		{Name: "tsconfig paths", Unresolved: "@/labs", Dir: srcDir, Expected: "src/labs.tsx"},
		{Name: "tsconfig paths with trailing slash", Unresolved: "@/utils/", Dir: srcDir, Expected: "src/utils/index.ts"},
		{Name: "workspace path", Unresolved: "ui/button", Dir: srcDir, Expected: "packages/ui/button.ts"},
		{Name: "workspace index", Unresolved: "ui", Dir: srcDir, Expected: "packages/ui/src/index.ts"},
	}

	lang := &Language{}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			resolved, err := lang.ResolvePath(tt.Unresolved, tt.Dir)
			require.NoError(t, err)
			require.Equal(t, filepath.Join(root, tt.Expected), resolved)
		})
	}
}

func TestParser_ResolveSubpathImports(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"package.json": `{
			"name": "subpath-app",
			"type": "module",
			"imports": {
				"#config": "./src/config.ts",
				"#utils/*": {
					"import": "./src/utils/*.ts",
					"default": "./src/utils/*.js"
				},
				"#/*": "./src/*.ts"
			}
		}`,
		"src/config.ts":     "",
		"src/utils/math.ts": "",
		"src/app.ts":        "",
	})
	srcDir := filepath.Join(root, "src")
	lang := &Language{}

	tests := []struct {
		Name       string
		Unresolved string
		Expected   string
	}{
		{Name: "exact subpath import", Unresolved: "#config", Expected: filepath.Join(srcDir, "config.ts")},
		{Name: "wildcard conditional subpath import", Unresolved: "#utils/math", Expected: filepath.Join(srcDir, "utils", "math.ts")},
		{Name: "TS 6.0 #/ root subpath import", Unresolved: "#/app", Expected: filepath.Join(srcDir, "app.ts")},
		{Name: "unmatched subpath import returns empty", Unresolved: "#unknown", Expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			resolved, err := lang.ResolvePath(tt.Unresolved, srcDir)
			require.NoError(t, err)
			require.Equal(t, tt.Expected, resolved)
		})
	}
}

func TestParser_ResolveModernTsConfig(t *testing.T) {
	lang := &Language{}

	t.Run("paths without baseUrl and no accidental bare resolution", func(t *testing.T) {
		root := t.TempDir()
		writeTestFiles(t, root, map[string]string{
			"package.json": `{"name": "ts6-app"}`,
			"tsconfig.json": `{
				"compilerOptions": {
					"paths": {
						"@/*": ["./src/*"]
					}
				}
			}`,
			"src/foo.ts":    "",
			"top/widget.ts": "",
		})

		resolved, err := lang.ResolvePath("@/foo", filepath.Join(root, "src"))
		require.NoError(t, err)
		require.Equal(t, filepath.Join(root, "src", "foo.ts"), resolved)

		// Without baseUrl, bare specifier matching a root folder must NOT resolve locally.
		bare, err := lang.ResolvePath("top/widget", filepath.Join(root, "src"))
		require.NoError(t, err)
		require.Equal(t, "", bare)
	})

	t.Run("extends with ${configDir} and inherited paths", func(t *testing.T) {
		root := t.TempDir()
		writeTestFiles(t, root, map[string]string{
			"tsconfig.base.json": `{
				"compilerOptions": {
					"paths": {
						"@shared/*": ["./shared/*"],
						"@/*": ["${configDir}/src/*"]
					}
				}
			}`,
			"shared/types.ts": "",
			"apps/web/tsconfig.json": `{
				"extends": "../../tsconfig.base.json"
			}`,
			"apps/web/src/home.ts": "",
		})

		webSrc := filepath.Join(root, "apps", "web", "src")

		sharedResolved, err := lang.ResolvePath("@shared/types", webSrc)
		require.NoError(t, err)
		require.Equal(t, filepath.Join(root, "shared", "types.ts"), sharedResolved)

		localResolved, err := lang.ResolvePath("@/home", webSrc)
		require.NoError(t, err)
		require.Equal(t, filepath.Join(webSrc, "home.ts"), localResolved)
	})

	t.Run("solution-style tsconfig with references", func(t *testing.T) {
		root := t.TempDir()
		writeTestFiles(t, root, map[string]string{
			"tsconfig.json": `{
				"files": [],
				"references": [
					{ "path": "./tsconfig.app.json" }
				]
			}`,
			"tsconfig.app.json": `{
				"compilerOptions": {
					"paths": {
						"@/*": ["./src/*"]
					}
				}
			}`,
			"src/main.ts": "",
		})

		resolved, err := lang.ResolvePath("@/main", filepath.Join(root, "src"))
		require.NoError(t, err)
		require.Equal(t, filepath.Join(root, "src", "main.ts"), resolved)
	})
}
