package golang_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	golang "github.com/gabotechs/dep-tree/internal/go"
	. "github.com/gabotechs/dep-tree/internal/language"
	"github.com/stretchr/testify/require"
)

type dummy = Language

func TestImports(t *testing.T) {
	tests := []struct {
		Name     string
		Expected [][2]string
	}{
		{
			Name: "imports.go",
			Expected: [][2]string{
				{"SymbolsImport", "internal/language/language.go"},
				{"EmptyImport", "internal/language/language.go"},
				{"Package", "internal/go/package.go"},
				{"PackagesInDir", "internal/go/package.go"},
				{"Language", "internal/go/language.go"},
				{"ImportsResult", "internal/language/language.go"},
				{"FileInfo", "internal/language/language.go"},
				{"File", "internal/go/package.go"},
				{"collectFileRefs", "internal/go/refs.go"},
			},
		},
		{
			Name: "exports.go",
			Expected: [][2]string{
				{"Language", "internal/go/language.go"},
				{"FileInfo", "internal/language/language.go"},
				{"File", "internal/go/package.go"},
				{"declaredSymbols", "internal/go/package.go"},
				{"ExportsResult", "internal/language/language.go"},
				{"ExportSymbol", "internal/language/language.go"},
				{"ExportEntry", "internal/language/language.go"},
			},
		},
		{
			Name: "package.go",
			Expected: [][2]string{
				{"Cached1In1OutErr", "internal/utils/cached.go"},
			},
		},
		{
			Name: "imports_test.go",
			Expected: [][2]string{
				{"NewLanguage", "internal/go/language.go"},
				{"ImportStmt", "internal/go/imports.go"},
				{"Config", "internal/go/config.go"},
				{"Language", "internal/language/language.go"},
				{"ImportEntry", "internal/language/language.go"},
				{"SymbolsImport", "internal/language/language.go"},
				{"EmptyImport", "internal/language/language.go"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			lang, err := golang.NewLanguage(".", &golang.Config{})
			a.NoError(err)
			file, err := lang.ParseFile(tt.Name)
			a.NoError(err)
			imports, err := lang.ParseImports(file)
			a.NoError(err)

			var actual [][2]string
			for _, imp := range imports.Imports {
				a.Equal(1, len(imp.Symbols))
				actual = append(actual, [2]string{imp.Symbols[0], imp.AbsPath})
			}

			var expected [][2]string
			for _, imp := range tt.Expected {
				expected = append(expected,
					[2]string{imp[0], filepath.Join(lang.Root.AbsDir, imp[1])},
				)
			}

			sort.Slice(actual, func(i, j int) bool {
				return actual[i][0] > actual[j][0]
			})
			sort.Slice(expected, func(i, j int) bool {
				return expected[i][0] > expected[j][0]
			})

			a.Equal(expected, actual)
		})
	}
}

func Test_ImportStmt(t *testing.T) {
	tests := []struct {
		Name    string
		IsLocal bool
		RelPath string
	}{
		{
			Name:    "github.com/stretchr/testify/require",
			IsLocal: false,
			RelPath: "",
		},
		{
			Name:    "github.com/gabotechs/dep-tree",
			IsLocal: true,
			RelPath: "",
		},
		{
			Name:    "dep_tree github.com/gabotechs/dep-tree",
			IsLocal: true,
			RelPath: "",
		},
		{
			Name:    "github.com/gabotechs/dep-tree/internal/golang",
			IsLocal: true,
			RelPath: "internal/golang",
		},
		{
			Name:    "go github.com/gabotechs/dep-tree/internal/golang",
			IsLocal: true,
			RelPath: "internal/golang",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			lang, err := golang.NewLanguage(".", &golang.Config{})
			a.NoError(err)
			nameSlices := strings.Split(tt.Name, " ")
			var importStmt golang.ImportStmt
			if len(nameSlices) == 1 {
				importStmt.ImportPath = nameSlices[0]
			} else {
				importStmt.ImportName = nameSlices[0]
				importStmt.ImportPath = nameSlices[1]
			}
			a.Equal(tt.IsLocal, importStmt.IsLocal(lang.GoMod.Module))
			a.Equal(tt.RelPath, importStmt.RelPath(lang.GoMod.Module))
		})
	}
}

func writeGoFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o600))
	}
}

func TestGoWorkspaceAndReplace(t *testing.T) {
	t.Run("go.work resolves sibling workspace modules and root package imports", func(t *testing.T) {
		root := t.TempDir()
		writeGoFiles(t, root, map[string]string{
			"go.work":    "go 1.26\n\nuse (\n\t./app\n\t./lib\n)\n",
			"app/go.mod": "module example.com/app\n\ngo 1.26\n",
			"app/cmd/main.go": `package main

import (
	"example.com/lib"
	"example.com/lib/sub"
)

func main() {
	lib.RootFn()
	sub.SubFn()
}
`,
			"lib/go.mod":   "module example.com/lib\n\ngo 1.26\n",
			"lib/root.go":  "package lib\n\nfunc RootFn() {}\n",
			"lib/sub/s.go": "package sub\n\nfunc SubFn() {}\n",
		})

		mainPath := filepath.Join(root, "app", "cmd", "main.go")
		lang, err := golang.NewLanguage(mainPath, &golang.Config{})
		require.NoError(t, err)

		fi, err := lang.ParseFile(mainPath)
		require.NoError(t, err)
		require.Equal(t, filepath.Join("app", "cmd", "main.go"), fi.RelPath)

		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		require.Empty(t, res.Errors)
		require.ElementsMatch(t, []ImportEntry{
			SymbolsImport([]string{"RootFn"}, filepath.Join(root, "lib", "root.go")),
			SymbolsImport([]string{"SubFn"}, filepath.Join(root, "lib", "sub", "s.go")),
		}, res.Imports)
	})

	t.Run("go.mod local replace directive resolves target module", func(t *testing.T) {
		root := t.TempDir()
		writeGoFiles(t, root, map[string]string{
			"app/go.mod": "module example.com/app\n\ngo 1.26\n\nreplace example.com/shared => ../shared\n",
			"app/main.go": `package main

import "example.com/shared/util"

func main() { util.Greet() }
`,
			"shared/go.mod":       "module example.com/shared\n\ngo 1.26\n",
			"shared/util/util.go": "package util\n\nfunc Greet() {}\n",
		})

		mainPath := filepath.Join(root, "app", "main.go")
		lang, err := golang.NewLanguage(mainPath, &golang.Config{})
		require.NoError(t, err)

		fi, err := lang.ParseFile(mainPath)
		require.NoError(t, err)

		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		require.Equal(t, []ImportEntry{
			SymbolsImport([]string{"Greet"}, filepath.Join(root, "shared", "util", "util.go")),
		}, res.Imports)
	})
}

func TestBlankImportsBuildTagsAndScopeResolution(t *testing.T) {
	t.Run("blank import targets init file", func(t *testing.T) {
		root := t.TempDir()
		writeGoFiles(t, root, map[string]string{
			"go.mod": "module example.com/mod\n\ngo 1.26\n",
			"main.go": `package main

import _ "example.com/mod/driver"

func main() {}
`,
			"driver/driver.go": "package driver\n\ntype Driver struct{}\n",
			"driver/reg.go":    "package driver\n\nfunc init() {}\n",
		})

		mainPath := filepath.Join(root, "main.go")
		lang, err := golang.NewLanguage(mainPath, &golang.Config{})
		require.NoError(t, err)
		fi, err := lang.ParseFile(mainPath)
		require.NoError(t, err)
		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		require.Equal(t, []ImportEntry{
			EmptyImport(filepath.Join(root, "driver", "reg.go")),
		}, res.Imports)
	})

	t.Run("build tags exclude ignored files and keep explicit file parsing working", func(t *testing.T) {
		root := t.TempDir()
		writeGoFiles(t, root, map[string]string{
			"go.mod":       "module example.com/mod\n\ngo 1.26\n",
			"a.go":         "package mod\n\nfunc Call() { Helper() }\n",
			"b_active.go":  "package mod\n\nfunc Helper() {}\n",
			"c_ignored.go": "//go:build ignore\n\npackage mod\n\nfunc Helper() {}\n",
		})

		aPath := filepath.Join(root, "a.go")
		lang, err := golang.NewLanguage(aPath, &golang.Config{})
		require.NoError(t, err)

		fi, err := lang.ParseFile(aPath)
		require.NoError(t, err)
		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		require.Equal(t, []ImportEntry{
			SymbolsImport([]string{"Helper"}, filepath.Join(root, "b_active.go")),
		}, res.Imports)

		// Explicitly parsing the build-ignored file still works.
		ignoredFi, err := lang.ParseFile(filepath.Join(root, "c_ignored.go"))
		require.NoError(t, err)
		require.Equal(t, "mod", ignoredFi.Package)
	})

	t.Run("shadowed package name and generic type params do not produce false edges", func(t *testing.T) {
		root := t.TempDir()
		writeGoFiles(t, root, map[string]string{
			"go.mod":     "module example.com/mod\n\ngo 1.26\n",
			"sub/sub.go": "package sub\n\nfunc Exported() {}\n",
			"types.go":   "package mod\n\ntype T struct{}\ntype Constraint interface{ ~int }\n",
			"main.go": `package mod

import "example.com/mod/sub"

type local struct{}
func (local) Exported() {}

func UseGeneric[T Constraint](x T) T {
	sub := local{}
	sub.Exported()
	return x
}
`,
		})

		mainPath := filepath.Join(root, "main.go")
		lang, err := golang.NewLanguage(mainPath, &golang.Config{})
		require.NoError(t, err)
		fi, err := lang.ParseFile(mainPath)
		require.NoError(t, err)
		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		// Should resolve Constraint from types.go, NOT sub.Exported (shadowed) and NOT T from types.go (type param).
		require.Equal(t, []ImportEntry{
			SymbolsImport([]string{"Constraint"}, filepath.Join(root, "types.go")),
		}, res.Imports)
	})
}
