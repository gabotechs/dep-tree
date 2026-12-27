package python

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/language"
)

func createPythonBenchProject(b *testing.B, numPackages, filesPerPkg int) string {
	b.Helper()
	root := b.TempDir()

	writeFile := func(rel, content string) {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			b.Fatal(err)
		}
	}

	writeFile("pyproject.toml", "[project]\nname = \"bench_app\"\nversion = \"0.1.0\"\n")
	writeFile("app/__init__.py", "")
	writeFile("app/shared/__init__.py", "from .util import clamp, format_id\n")
	writeFile("app/shared/util.py", `"""Shared helpers."""


def clamp(v: int, lo: int, hi: int) -> int:
    return max(lo, min(hi, v))


def format_id(raw: str) -> str:
    return raw.strip().lower()
`)

	var entryImports strings.Builder
	for p := 0; p < numPackages; p++ {
		var pkgInit strings.Builder
		for f := 0; f < filesPerPkg; f++ {
			fnName := fmt.Sprintf("fn_%d_%d", p, f)
			var src strings.Builder
			src.WriteString("from app.shared import clamp, format_id\n")
			if f > 0 {
				fmt.Fprintf(&src, "from .mod_%d import fn_%d_%d\n", f-1, p, f-1)
			}
			if p > 0 && f == 0 {
				fmt.Fprintf(&src, "from app.pkg_%d import fn_%d_0\n", p-1, p-1)
			}
			fmt.Fprintf(&src, `

class Item_%d_%d:
    def __init__(self, name: str, value: int) -> None:
        self.name = format_id(name)
        self.value = clamp(value, 0, 100)


def %s(name: str, value: int) -> int:
    item = Item_%d_%d(name, value)
    return len(item.name) + item.value
`, p, f, fnName, p, f)

			writeFile(fmt.Sprintf("app/pkg_%d/mod_%d.py", p, f), src.String())
			fmt.Fprintf(&pkgInit, "from .mod_%d import %s\n", f, fnName)
		}
		writeFile(fmt.Sprintf("app/pkg_%d/__init__.py", p), pkgInit.String())
		fmt.Fprintf(&entryImports, "from app.pkg_%d import fn_%d_%d\n", p, p, filesPerPkg-1)
	}

	writeFile("app/main.py", entryImports.String()+"\n\ndef main() -> None:\n    pass\n")
	return filepath.Join(root, "app/main.py")
}

func BenchmarkLoadGraph(b *testing.B) {
	entry := createPythonBenchProject(b, 10, 5) // 10 pkgs * 5 mods + 10 __init__.py + shared + main = 63 files
	lang, err := MakePythonLanguage(&Config{})
	if err != nil {
		b.Fatal(err)
	}

	for _, unwrap := range []bool{false, true} {
		name := "Direct"
		if unwrap {
			name = "UnwrapProxyExports"
		}
		b.Run(name, func(b *testing.B) {
			b.ResetTimer()
			for b.Loop() {
				parser := language.NewParser(lang)
				parser.UnwrapProxyExports = unwrap
				g := graph.NewGraph[*language.FileInfo]()
				if err := g.Load([]string{entry}, parser, nil); err != nil {
					b.Fatal(err)
				}
				if len(g.AllNodes()) < 50 {
					b.Fatalf("expected at least 50 nodes, got %d", len(g.AllNodes()))
				}
			}
		})
	}
}
