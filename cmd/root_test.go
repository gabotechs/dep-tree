package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gabotechs/dep-tree/internal/config"
	"github.com/gabotechs/dep-tree/internal/js"
	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/python"
	"github.com/gabotechs/dep-tree/internal/rust"
	"github.com/stretchr/testify/require"

	"github.com/gabotechs/dep-tree/internal/utils"
)

const testFolder = ".root_test"

func TestRoot(t *testing.T) {
	absTestFolder, err := filepath.Abs(testFolder)
	require.NoError(t, err)

	tests := []struct {
		Name              string
		JustExpectAtLeast int
		InEmptyDir        bool
	}{
		{
			Name:              "",
			JustExpectAtLeast: 100,
		},
		{
			Name:              "help",
			JustExpectAtLeast: 100,
		},
		{
			Name: "entropy .root_test/main.py --no-browser-open",
		},
		{
			Name: ".root_test/main.py --no-browser-open",
		},
		{
			Name: "tree",
		},
		{
			Name: "tree random.pdf",
		},
		{
			Name: "tree random.js",
		},
		{
			Name: "tree random.py",
		},
		{
			Name: "random.py",
		},
		{
			Name:       "check",
			InEmptyDir: true,
		},
		{
			Name: "check --config .root_test/.dep-tree.yml",
		},
		{
			Name: "--config .root_test/.dep-tree.yml",
		},
		{
			Name: "check --config .root_test/.dep-tree.yml-bad-path",
		},
		{
			Name: "tree .root_test/main.py --json",
		},
		{
			Name: "tree .root_test/main.py --json --files !.root_test/dep.py",
		},
		{
			Name:              "tree .root_test/main.py --json --files !.root_test/*.py",
			JustExpectAtLeast: 90,
		},
		{
			Name: "tree .root_test/main.py --json --files !.root_test/d*.py",
		},
		{
			Name: "tree .root_test/main.py --json --config .root_test/.dep-tree.yml",
		},
		{
			Name: "tree .root_test/main.py --json --config .root_test/.dep-tree.yml",
		},
		{
			Name: "tree .root_test/main.py --json --config .root_test/.dep-tree.yml-bad-path",
		},
		{
			Name: "tree .root_test/main.py --json --config .root_test/.dep-tree.yml-bad-path",
		},
		{
			Name: "explain .root_test/*.py",
		},
		{
			Name: "explain .root_test/* ./**/dep.py",
		},
		{
			Name: "explain .root_test/*.py ./**/dep.py",
		},
		{
			Name: "explain .root_test/*.py ./**/deps.py foo.bar",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if tt.InEmptyDir {
				dir := t.TempDir()
				require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0o700))
				t.Chdir(dir)
			}
			args := strings.Split(tt.Name, " ")
			if tt.Name == "" {
				args = []string{}
			}
			root := NewRoot(args)
			b := bytes.NewBufferString("")
			root.SetOut(b)
			err := root.Execute()
			name := tt.Name + ".txt"
			name = strings.ReplaceAll(name, "/", "_")
			name = strings.ReplaceAll(name, "-", "_")
			name = strings.ReplaceAll(name, "*", "_")
			if tt.JustExpectAtLeast > 0 {
				a := require.New(t)
				if err != nil {
					a.Greater(len(err.Error()), tt.JustExpectAtLeast)
				} else {
					a.Greater(len(b.String()), tt.JustExpectAtLeast)
				}
			} else {
				if err != nil {
					utils.GoldenTest(t, filepath.Join(absTestFolder, name), err.Error())
				} else {
					utils.GoldenTest(t, filepath.Join(absTestFolder, name), b.String())
				}
			}
		})
	}
}

func TestInferLang(t *testing.T) {
	tests := []struct {
		Name     string
		Files    []string
		Expected language.Language
		Error    string
	}{
		{
			Name:  "zero files",
			Files: []string{},
			Error: "at least 1 file must be provided for inferring the language",
		},
		{
			Name:     "only 1 file",
			Files:    []string{"foo.js"},
			Expected: &js.Language{},
		},
		{
			Name:     "majority of files",
			Files:    []string{"foo.js", "bar.rs", "foo.rs", "foo.py"},
			Expected: &rust.Language{},
		},
		{
			Name:     "unrelated files",
			Files:    []string{"foo.py", "foo.pdf"},
			Expected: &python.Language{},
		},
		{
			Name:  "no match",
			Files: []string{"foo.pdf", "bar.docx"},
			Error: "none of the provided files belong to the a supported language",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			lang, err := inferLang(tt.Files, &config.Config{})
			if tt.Error != "" {
				a.ErrorContains(err, tt.Error)
			} else {
				a.NoError(err)
				a.IsType(tt.Expected, lang)
			}
		})
	}
}

func TestFilesFromArgs(t *testing.T) {
	absPath, _ := filepath.Abs("..")

	tests := []struct {
		Name     string
		Input    []string
		Expected []string
		Error    string
	}{
		{
			Name:  "Single file",
			Input: []string{"root_test.go"},
			Expected: []string{
				filepath.Join("cmd", "root_test.go"),
			},
		},
		{
			Name:  "Two files",
			Input: []string{"root_test.go", "root.go"},
			Expected: []string{
				filepath.Join("cmd", "root_test.go"),
				filepath.Join("cmd", "root.go"),
			},
		},
		{
			Name:  "Non existing file",
			Input: []string{"NON_EXISTING_FILE.go"},
			Error: "NON_EXISTING_FILE.go does not match with any existing file",
		},
		{
			Name:  "With relative path",
			Input: []string{filepath.Join("..", "cmd", "root_test.go")},
			Expected: []string{
				filepath.Join("cmd", "root_test.go"),
			},
		},
		{
			Name:  "Single globstar expansion",
			Input: []string{"*oot_test.go"},
			Expected: []string{
				filepath.Join("cmd", "root_test.go"),
			},
		},
		{
			Name:  "With relative path and single globstar expansion",
			Input: []string{filepath.Join("..", "cmd", "*oot_test.go")},
			Expected: []string{
				filepath.Join("cmd", "root_test.go"),
			},
		},
		{
			Name:  "Single globstar should not include dirs",
			Input: []string{filepath.Join("..", "cmd", "*")},
			Expected: []string{
				filepath.Join("cmd", "check.go"),
				filepath.Join("cmd", "config.go"),
				filepath.Join("cmd", "entropy.go"),
				filepath.Join("cmd", "explain.go"),
				filepath.Join("cmd", "root.go"),
				filepath.Join("cmd", "root_test.go"),
				filepath.Join("cmd", "tree.go"),
			},
		},
		{
			Name:  "Double globstar expansion (1)",
			Input: []string{"../internal/**/*mports_test.go"},
			Expected: []string{
				filepath.Join("internal", "go", "imports_test.go"),
				filepath.Join("internal", "js", "imports_test.go"),
				filepath.Join("internal", "python", "imports_test.go"),
				filepath.Join("internal", "rust", "imports_test.go"),
				filepath.Join("internal", "language", "imports_test.go"),
			},
		},
		{
			Name:  "Double globstar expansion (2)",
			Input: []string{"../internal/**/grammar_test.go"},
			Expected: []string{
				filepath.Join("internal", "js", "js_grammar", "grammar_test.go"),
			},
		},
		{
			Name:  "Double globstar expansion (3)",
			Input: []string{"../../dep-tree/inte*/**/grammar_test.go"},
			Expected: []string{
				filepath.Join("internal", "js", "js_grammar", "grammar_test.go"),
			},
		},
		{
			Name:  "Double globstar expansion (4)",
			Input: []string{filepath.Join(absPath, "../dep-tree/internal/**/grammar_test.go")},
			Expected: []string{
				filepath.Join("internal", "js", "js_grammar", "grammar_test.go"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			result, err := filesFromArgs(tt.Input, "")
			if tt.Error != "" {
				a.ErrorContains(err, tt.Error)
			} else {
				a.NoError(err)
				slices.Sort(tt.Expected)
				slices.Sort(result)
				expected := make([]string, len(tt.Expected))
				for i, f := range tt.Expected {
					expected[i] = filepath.Join(absPath, f)
				}

				a.Equal(expected, result)
			}
		})
	}
}

func TestFlagPrecedenceOverConfigFile(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "pyproject.toml"), []byte("[project]\nname = \"demo\"\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "dep.py"), []byte("X = 1\n"), 0o600))
	mainPath := filepath.Join(root, "main.py")
	require.NoError(t, os.WriteFile(mainPath, []byte("if True:\n    import dep\n"), 0o600))
	cfgPath := filepath.Join(root, ".dep-tree.yml")
	require.NoError(t, os.WriteFile(cfgPath, []byte("python:\n  excludeConditionalImports: true\n"), 0o600))

	runTree := func(args ...string) map[string]any {
		t.Helper()
		cmd := NewRoot(args)
		var out bytes.Buffer
		cmd.SetOut(&out)
		require.NoError(t, cmd.Execute())
		var parsed struct {
			Tree map[string]any `json:"tree"`
		}
		require.NoError(t, json.Unmarshal(out.Bytes(), &parsed))
		return parsed.Tree
	}

	t.Run("config file setting applies when CLI flag is not passed", func(t *testing.T) {
		tree := runTree("tree", mainPath, "--json", "--config", cfgPath)
		require.Nil(t, tree["main.py"])
	})

	t.Run("explicit CLI flag overrides config file setting", func(t *testing.T) {
		tree := runTree("tree", mainPath, "--json", "--config", cfgPath, "--python-exclude-conditional-imports=false")
		require.Equal(t, map[string]any{"dep.py": nil}, tree["main.py"])
	})

	t.Run("explicit CLI flag applies without config file", func(t *testing.T) {
		noCfgRoot := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(noCfgRoot, "pyproject.toml"), []byte("[project]\nname = \"demo\"\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(noCfgRoot, "dep.py"), []byte("X = 1\n"), 0o600))
		noCfgMain := filepath.Join(noCfgRoot, "main.py")
		require.NoError(t, os.WriteFile(noCfgMain, []byte("if True:\n    import dep\n"), 0o600))

		tree := runTree("tree", noCfgMain, "--json", "--python-exclude-conditional-imports")
		require.Nil(t, tree["main.py"])
	})
}

func TestWorkingDirectoryIndependence(t *testing.T) {
	writeFiles := func(t *testing.T, root string, files map[string]string) {
		t.Helper()
		for rel, content := range files {
			full := filepath.Join(root, filepath.FromSlash(rel))
			require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
			require.NoError(t, os.WriteFile(full, []byte(content), 0o600))
		}
	}

	runCmd := func(t *testing.T, dir string, args ...string) string {
		t.Helper()
		t.Chdir(dir)
		cmd := NewRoot(args)
		var out bytes.Buffer
		cmd.SetOut(&out)
		require.NoError(t, cmd.Execute())
		return out.String()
	}

	t.Run("rust workspace with .dep-tree.yml gives identical tree, entropy, and explain results from any cwd", func(t *testing.T) {
		outer := t.TempDir()
		repo := filepath.Join(outer, "github", "datafusion-distributed")
		crate := filepath.Join(repo, "datafusion", "distributed")
		require.NoError(t, os.MkdirAll(filepath.Join(repo, ".git"), 0o700))

		writeFiles(t, repo, map[string]string{
			".dep-tree.yml": "files:\n  - '!**/stage.rs'\n",
			"Cargo.toml":    "[workspace]\nmembers = [\"datafusion/distributed\"]\n",
			"datafusion/distributed/Cargo.toml": `[package]
name = "datafusion-distributed"
version = "0.1.0"
`,
			"datafusion/distributed/src/lib.rs": `mod stage;
mod helper;
use stage::run;
use helper::help;
`,
			"datafusion/distributed/src/stage.rs":  "pub fn run() {}\n",
			"datafusion/distributed/src/helper.rs": "pub fn help() {}\n",
		})

		treeFromOuter := runCmd(t, outer, "tree", "github/datafusion-distributed/datafusion/distributed/src/lib.rs", "--json")
		treeFromRepo := runCmd(t, repo, "tree", "datafusion/distributed/src/lib.rs", "--json")
		treeFromCrate := runCmd(t, crate, "tree", "src/lib.rs", "--json")

		require.Equal(t, treeFromRepo, treeFromOuter)
		require.Equal(t, treeFromRepo, treeFromCrate)
		require.Contains(t, treeFromRepo, "helper.rs")
		require.NotContains(t, treeFromRepo, "stage.rs")

		renderOuter := filepath.Join(t.TempDir(), "outer.html")
		renderRepo := filepath.Join(t.TempDir(), "repo.html")
		runCmd(t, outer, "github/datafusion-distributed/datafusion/distributed/src/lib.rs", "--no-browser-open", "--render-path", renderOuter)
		runCmd(t, repo, "datafusion/distributed/src/lib.rs", "--no-browser-open", "--render-path", renderRepo)

		htmlOuter, err := os.ReadFile(renderOuter)
		require.NoError(t, err)
		htmlRepo, err := os.ReadFile(renderRepo)
		require.NoError(t, err)
		require.Equal(t, string(htmlRepo), string(htmlOuter))

		explainFromOuter := runCmd(t, outer, "explain", "github/datafusion-distributed/datafusion/distributed/src/lib.rs", "github/datafusion-distributed/datafusion/distributed/src/*.rs")
		explainFromRepo := runCmd(t, repo, "explain", "datafusion/distributed/src/lib.rs", "datafusion/distributed/src/*.rs")
		require.Equal(t, explainFromRepo, explainFromOuter)
		require.Contains(t, explainFromRepo, "helper.rs")
		require.NotContains(t, explainFromRepo, "stage.rs")
	})

	t.Run("outer .dep-tree.yml does not leak into a git repo without one", func(t *testing.T) {
		outer := t.TempDir()
		repo := filepath.Join(outer, "github", "demo")
		require.NoError(t, os.MkdirAll(filepath.Join(repo, ".git"), 0o700))

		writeFiles(t, outer, map[string]string{
			".dep-tree.yml": "files:\n  - '!**/helper.rs'\n",
		})
		writeFiles(t, repo, map[string]string{
			"Cargo.toml":    "[package]\nname = \"demo\"\nversion = \"0.1.0\"\n",
			"src/lib.rs":    "mod helper;\nuse helper::help;\n",
			"src/helper.rs": "pub fn help() {}\n",
		})

		treeFromOuter := runCmd(t, outer, "tree", "github/demo/src/lib.rs", "--json")
		treeFromRepo := runCmd(t, repo, "tree", "src/lib.rs", "--json")
		require.Equal(t, treeFromRepo, treeFromOuter)
		require.Contains(t, treeFromOuter, "helper.rs")
	})

	t.Run("check discovers repo .dep-tree.yml when run from a subdirectory", func(t *testing.T) {
		repo := t.TempDir()
		sub := filepath.Join(repo, "src")
		require.NoError(t, os.MkdirAll(filepath.Join(repo, ".git"), 0o700))
		writeFiles(t, repo, map[string]string{
			".dep-tree.yml":  "check:\n  entrypoints:\n    - src/main.py\n  components:\n    main:\n      in: src/main.py\n      mayDependOn: []\n    secret:\n      in: src/secret.py\n      mayDependOn: []\n",
			"pyproject.toml": "[project]\nname = \"demo\"\n",
			"src/secret.py":  "X = 1\n",
			"src/main.py":    "from src import secret\n",
		})

		t.Chdir(sub)
		err := NewRoot([]string{"check"}).Execute()
		require.Error(t, err)
		require.Contains(t, err.Error(), "src/main.py -> src/secret.py")
	})

	t.Run("relative pythonPath in .dep-tree.yml resolves relative to config dir regardless of cwd", func(t *testing.T) {
		outer := t.TempDir()
		repo := filepath.Join(outer, "project")
		require.NoError(t, os.MkdirAll(filepath.Join(repo, ".git"), 0o700))
		writeFiles(t, repo, map[string]string{
			".dep-tree.yml":   "python:\n  pythonPath:\n    - extra_libs\n",
			"pyproject.toml":  "[project]\nname = \"demo\"\n",
			"extra_libs/m.py": "VAL = 1\n",
			"app/main.py":     "import m\n",
		})

		treeFromOuter := runCmd(t, outer, "tree", "project/app/main.py", "--json")
		treeFromRepo := runCmd(t, repo, "tree", "app/main.py", "--json")
		require.Equal(t, treeFromRepo, treeFromOuter)
		require.Contains(t, treeFromOuter, "extra_libs/m.py")
	})
}

func TestCheckEntrypoints(t *testing.T) {
	t.Run("resolves Go entrypoints relative to config directory", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/demo\n\ngo 1.21\n"), 0o600))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "pkg", "a"), 0o700))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "pkg", "b"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(root, "pkg", "b", "b.go"), []byte("package b\n\nconst Val = 1\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "pkg", "a", "a.go"), []byte("package a\n\nimport \"example.com/demo/pkg/b\"\n\nvar X = b.Val\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nimport \"example.com/demo/pkg/a\"\n\nfunc main() { _ = a.X }\n"), 0o600))

		cfgPath := filepath.Join(root, ".dep-tree.yml")
		cfgYAML := "check:\n  entrypoints:\n    - main.go\n  components:\n    main:\n      in: main.go\n      mayDependOn: [a]\n    a:\n      in: 'pkg/a/**'\n      mayDependOn: []\n    b:\n      in: 'pkg/b/**'\n      mayDependOn: []\n"
		require.NoError(t, os.WriteFile(cfgPath, []byte(cfgYAML), 0o600))

		err := NewRoot([]string{"check", "--config", cfgPath}).Execute()
		require.Error(t, err)
		require.Contains(t, err.Error(), "pkg/a/a.go -> pkg/b/b.go")
	})

	t.Run("expands glob patterns in entrypoints", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "pyproject.toml"), []byte("[project]\nname = \"demo\"\n"), 0o600))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "src"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(root, "src", "secret.py"), []byte("X = 1\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "src", "entry.py"), []byte("from src import secret\n"), 0o600))

		cfgPath := filepath.Join(root, ".dep-tree.yml")
		cfgYAML := "check:\n  entrypoints:\n    - 'src/*'\n  components:\n    entry:\n      in: src/entry.py\n      mayDependOn: []\n    secret:\n      in: src/secret.py\n      mayDependOn: []\n"
		require.NoError(t, os.WriteFile(cfgPath, []byte(cfgYAML), 0o600))

		err := NewRoot([]string{"check", "--config", cfgPath}).Execute()
		require.Error(t, err)
		require.Contains(t, err.Error(), "src/entry.py -> src/secret.py")
	})

	t.Run("accepts absolute paths in entrypoints", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "pyproject.toml"), []byte("[project]\nname = \"demo\"\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "dep.py"), []byte("X = 1\n"), 0o600))
		mainPath := filepath.Join(root, "main.py")
		require.NoError(t, os.WriteFile(mainPath, []byte("import dep\n"), 0o600))

		cfgPath := filepath.Join(root, ".dep-tree.yml")
		cfgYAML := "check:\n  entrypoints:\n    - " + mainPath + "\n"
		require.NoError(t, os.WriteFile(cfgPath, []byte(cfgYAML), 0o600))

		err := NewRoot([]string{"check", "--config", cfgPath}).Execute()
		require.NoError(t, err)
	})

	t.Run("missing entrypoints error names the config file", func(t *testing.T) {
		root := t.TempDir()
		cfgPath := filepath.Join(root, "custom.yml")
		require.NoError(t, os.WriteFile(cfgPath, []byte("check:\n  entrypoints: []\n"), 0o600))

		err := NewRoot([]string{"check", "--config", cfgPath}).Execute()
		require.Error(t, err)
		require.Contains(t, err.Error(), cfgPath)
	})
}

func TestCheckComponentsCLI(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "pyproject.toml"), []byte("[project]\nname = \"demo\"\n"), 0o600))
	for rel, body := range map[string]string{
		"src/app/main.py":     "from src.legacy import old\nfrom src.utils import helper\n",
		"src/legacy/old.py":   "X = 1\n",
		"src/utils/helper.py": "Y = 2\n",
		".dep-tree.yaml": `check:
  entrypoints:
    - src/app/main.py
  components:
    app:
      in: src/app/**
      mayDependOn: []
      warnDependOn:
        - to: legacy
          reason: migrate off legacy
    legacy:
      in: src/legacy/**
      mayDependOn: []
    utils:
      in: src/utils/**
      common: true
      mayDependOn: []
`,
	} {
		full := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
		require.NoError(t, os.WriteFile(full, []byte(body), 0o600))
	}

	cmd := NewRoot([]string{"check", "--config", filepath.Join(root, ".dep-tree.yaml")})
	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	require.NoError(t, cmd.Execute())
	require.Contains(t, stderr.String(), "Warnings:")
	require.Contains(t, stderr.String(), "[app -> legacy] src/app/main.py -> src/legacy/old.py")
	require.Contains(t, stderr.String(), "migrate off legacy")
}

func TestFilesFilterCLI(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".git"), 0o700))
	for rel, body := range map[string]string{
		"pyproject.toml":  "[project]\nname = \"demo\"\n",
		"src/main.py":     "from src.gen import drop, keep\nfrom src import util\n",
		"src/gen/drop.py": "X = 1\n",
		"src/gen/keep.py": "Y = 2\n",
		"src/util.py":     "Z = 3\n",
		".dep-tree.yml": `files:
  - 'src/**'
  - '!src/gen/**'
  - 'src/gen/keep.py'
`,
	} {
		full := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
		require.NoError(t, os.WriteFile(full, []byte(body), 0o600))
	}

	t.Chdir(root)

	runOut := func(args ...string) string {
		t.Helper()
		cmd := NewRoot(args)
		var out bytes.Buffer
		cmd.SetOut(&out)
		require.NoError(t, cmd.Execute())
		return out.String()
	}

	t.Run("ordered config files include, exclude, and re-include", func(t *testing.T) {
		out := runOut("tree", "src/main.py", "--json")
		require.Contains(t, out, "src/util.py")
		require.Contains(t, out, "src/gen/keep.py")
		require.NotContains(t, out, "src/gen/drop.py")
	})

	t.Run("CLI --files appends after config files", func(t *testing.T) {
		out := runOut("tree", "src/main.py", "--json", "--files", "!src/util.py", "--files", "src/gen/drop.py")
		require.NotContains(t, out, "src/util.py")
		require.Contains(t, out, "src/gen/keep.py")
		require.Contains(t, out, "src/gen/drop.py")
	})

	t.Run("explain honors config files", func(t *testing.T) {
		out := runOut("explain", "src/main.py", "src/**/*.py")
		require.Contains(t, out, "src/util.py")
		require.Contains(t, out, "src/gen/keep.py")
		require.NotContains(t, out, "src/gen/drop.py")
	})
}

func TestJsExcludeDynamicImports(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for name, content := range map[string]string{
		"package.json": `{"name": "demo"}`,
		"main.ts":      `import "./startup"; const load = () => import("./lazy"); require("./eager");`,
		"startup.ts":   "",
		"eager.ts":     "",
		"lazy.ts":      `import "./leaf";`,
		"leaf.ts":      "",
		"static.yml":   "js:\n  excludeDynamicImports: true\n",
	} {
		require.NoError(t, os.WriteFile(name, []byte(content), 0o600))
	}

	for _, tt := range []struct {
		name    string
		args    []string
		exclude bool
	}{
		{name: "follow dynamic imports by default"},
		{name: "exclude by flag", args: []string{"--js-exclude-dynamic-imports"}, exclude: true},
		{name: "exclude by config", args: []string{"--config", "static.yml"}, exclude: true},
		{name: "explicit false overrides config", args: []string{"--config", "static.yml", "--js-exclude-dynamic-imports=false"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewRoot(append([]string{"tree", "main.ts", "--json"}, tt.args...))
			var out bytes.Buffer
			cmd.SetOut(&out)
			require.NoError(t, cmd.Execute())
			var result struct {
				Tree map[string]any `json:"tree"`
			}
			require.NoError(t, json.Unmarshal(out.Bytes(), &result))
			want := map[string]any{"startup.ts": nil, "eager.ts": nil}
			if !tt.exclude {
				want["lazy.ts"] = map[string]any{"leaf.ts": nil}
			}
			require.Equal(t, want, result.Tree["main.ts"])
		})
	}
}
