package python

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/python/python_grammar"

	"github.com/stretchr/testify/require"
)

const importsTestFolder = ".imports_test"

func TestLanguage_ParseImports(t *testing.T) {
	importsTestFolder, _ := filepath.Abs(importsTestFolder)

	tests := []struct {
		Name                      string
		File                      string
		Entrypoint                string
		Expected                  []language.ImportEntry
		ExpectedErrors            []string
		ExcludeConditionalImports bool
	}{
		{
			Name:       "main.py",
			File:       "main.py",
			Entrypoint: "main.py",
			Expected: []language.ImportEntry{
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "foo.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "main.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "main.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "module", "__init__.py")),
				language.SymbolsImport([]string{"main"}, filepath.Join(importsTestFolder, "src", "main.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "main.py")),
				language.SymbolsImport([]string{"main"}, filepath.Join(importsTestFolder, "src", "main.py")),
				language.AllImport(filepath.Join(importsTestFolder, "src", "module", "__init__.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "module", "module.py")),
				language.SymbolsImport([]string{"bar"}, filepath.Join(importsTestFolder, "src", "module", "__init__.py")),
			},
			ExpectedErrors: []string{
				"cannot import file src.py from directory",
				"cannot import file un_existing.py from directory",
			},
		},
		{
			Name:                      "main.py",
			File:                      "main.py",
			Entrypoint:                "main.py",
			ExcludeConditionalImports: true,
			Expected: []language.ImportEntry{
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "foo.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "main.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "main.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "module", "__init__.py")),
				// language.SymbolsImport([]string{"main"}, filepath.Join(importsTestFolder, "src", "main.py")),
				// language.EmptyImport(filepath.Join(importsTestFolder, "src", "main.py")),
				language.SymbolsImport([]string{"main"}, filepath.Join(importsTestFolder, "src", "main.py")),
				language.AllImport(filepath.Join(importsTestFolder, "src", "module", "__init__.py")),
				language.EmptyImport(filepath.Join(importsTestFolder, "src", "module", "module.py")),
				language.SymbolsImport([]string{"bar"}, filepath.Join(importsTestFolder, "src", "module", "__init__.py")),
			},
			ExpectedErrors: []string{
				"cannot import file src.py from directory",
				"cannot import file un_existing.py from directory",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			lang, err := MakePythonLanguage(&Config{
				ExcludeConditionalImports: tt.ExcludeConditionalImports,
			})
			a.NoError(err)

			parsed, err := lang.ParseFile(filepath.Join(importsTestFolder, tt.File))
			a.NoError(err)

			result, err := lang.ParseImports(parsed)
			a.NoError(err)
			a.Equal(tt.Expected, result.Imports)

			a.Equal(len(tt.ExpectedErrors), len(result.Errors))
			if result.Errors != nil {
				for i, err := range result.Errors {
					a.ErrorContains(err, tt.ExpectedErrors[i])
				}
			}
		})
	}
}

func TestLanguage_ParseImports_Errors(t *testing.T) {
	tests := []struct {
		Name           string
		File           python_grammar.File
		ExpectedErrors []string
	}{
		{
			Name: "Import Errors",
			File: python_grammar.File{
				Statements: []*python_grammar.Statement{
					nil,
					{
						FromImport: &python_grammar.FromImport{
							Relative: make([]bool, 3),
							Path:     []string{"non-existent"},
						},
					},
				},
			},
			ExpectedErrors: []string{
				"could not resolve relative import",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			lang, err := MakePythonLanguage(nil)
			a.NoError(err)

			file := language.FileInfo{Content: &tt.File}

			result, err := lang.ParseImports(&file)
			a.NoError(err)

			a.Equal(len(tt.ExpectedErrors), len(result.Errors))
			if result.Errors != nil {
				for i, err := range result.Errors {
					a.ErrorContains(err, tt.ExpectedErrors[i])
				}
			}
		})
	}
}

func writePyFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o600))
	}
}

func TestPythonModernLayoutsAndWorkspaces(t *testing.T) {
	t.Run("src layout, uv workspace members, uv sources, and subpackage resolution", func(t *testing.T) {
		root := t.TempDir()
		writePyFiles(t, root, map[string]string{
			"pyproject.toml": `[tool.uv.workspace]
members = ["packages/*"]
exclude = ["packages/ignored"]

[tool.uv.sources]
extra = { path = "vendor/extra" }
`,
			"packages/core/pyproject.toml": `[project]
name = "core"
`,
			"packages/core/src/core/__init__.py":     "",
			"packages/core/src/core/sub/__init__.py": "",
			"packages/core/src/core/util.py":         "def helper(): pass\n",
			"packages/app/pyproject.toml": `[project]
name = "app"
`,
			"packages/app/src/app/main.py": `import core.util, extra.mod as em
lazy from core import sub, util
from stubs import api
`,
			"packages/ignored/pyproject.toml":     "[project]\nname = \"ignored\"\n",
			"packages/ignored/src/ignored/mod.py": "",
			"vendor/extra/src/extra/__init__.py":  "",
			"vendor/extra/src/extra/mod.py":       "",
			"packages/app/src/stubs/__init__.pyi": "",
			"packages/app/src/stubs/api.pyi":      "def f() -> None: ...\n",
		})

		lang, err := MakePythonLanguage(&Config{})
		require.NoError(t, err)

		mainPath := filepath.Join(root, "packages", "app", "src", "app", "main.py")
		fi, err := lang.ParseFile(mainPath)
		require.NoError(t, err)
		require.Equal(t, filepath.Join("packages", "app", "src", "app", "main.py"), fi.RelPath)

		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		require.Empty(t, res.Errors)
		require.Equal(t, []language.ImportEntry{
			language.EmptyImport(filepath.Join(root, "packages", "core", "src", "core", "util.py")),
			language.EmptyImport(filepath.Join(root, "vendor", "extra", "src", "extra", "mod.py")),
			language.EmptyImport(filepath.Join(root, "packages", "core", "src", "core", "sub", "__init__.py")),
			language.EmptyImport(filepath.Join(root, "packages", "core", "src", "core", "util.py")),
			language.EmptyImport(filepath.Join(root, "packages", "app", "src", "stubs", "api.pyi")),
		}, res.Imports)
	})

	t.Run("namespace directory from-import resolves all names and subpackages", func(t *testing.T) {
		root := t.TempDir()
		writePyFiles(t, root, map[string]string{
			"pyproject.toml":     "[project]\nname = \"demo\"\n",
			"ns/a.py":            "X = 1\n",
			"ns/b.pyi":           "Y: int\n",
			"ns/sub/__init__.py": "",
			"app.py":             "from ns import a, b, sub\n",
		})

		lang, err := MakePythonLanguage(&Config{})
		require.NoError(t, err)

		fi, err := lang.ParseFile(filepath.Join(root, "app.py"))
		require.NoError(t, err)
		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		require.Empty(t, res.Errors)
		require.Equal(t, []language.ImportEntry{
			language.EmptyImport(filepath.Join(root, "ns", "a.py")),
			language.EmptyImport(filepath.Join(root, "ns", "b.pyi")),
			language.EmptyImport(filepath.Join(root, "ns", "sub", "__init__.py")),
		}, res.Imports)
	})

	t.Run("PYTHONPATH uses OS list separator without mutating caller config", func(t *testing.T) {
		root := t.TempDir()
		libDir := filepath.Join(root, "extlib")
		writePyFiles(t, root, map[string]string{
			"extlib/m.py": "VAL = 1\n",
			"app.py":      "import m\n",
		})
		t.Setenv("PYTHONPATH", libDir+string(os.PathListSeparator)+filepath.Join(root, "other"))

		cfg := &Config{PythonPath: []string{filepath.Join(root, "initial")}}
		lang, err := MakePythonLanguage(cfg)
		require.NoError(t, err)
		require.Equal(t, []string{filepath.Join(root, "initial")}, cfg.PythonPath)

		fi, err := lang.ParseFile(filepath.Join(root, "app.py"))
		require.NoError(t, err)
		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		require.Equal(t, []language.ImportEntry{
			language.EmptyImport(filepath.Join(libDir, "m.py")),
		}, res.Imports)
	})
}

func TestPythonSearchDirsFromMapsAreOrderedByKey(t *testing.T) {
	root := t.TempDir()
	writePyFiles(t, root, map[string]string{
		"pyproject.toml": `[tool.setuptools.package-dir]
zeta = "lib/zeta"
alpha = "lib/alpha"
mid = "lib/mid"

[tool.uv.sources]
zz = { path = "vendor/zz" }
aa = { path = "vendor/aa" }
mm = { path = "vendor/mm" }
`,
		"lib/zeta/common.py":  "",
		"lib/alpha/common.py": "",
		"lib/mid/common.py":   "",
		"vendor/zz/shared.py": "",
		"vendor/aa/shared.py": "",
		"vendor/mm/shared.py": "",
	})

	expected := []string{
		filepath.Join(root, "lib", "alpha"),
		filepath.Join(root, "lib", "mid"),
		filepath.Join(root, "lib", "zeta"),
		filepath.Join(root, "vendor", "aa"),
		filepath.Join(root, "vendor", "mm"),
		filepath.Join(root, "vendor", "zz"),
	}
	// Map iteration order is random, so read the file several times.
	for range 20 {
		require.Equal(t, expected, _readPyProject(root).searchDirs)
	}
}
