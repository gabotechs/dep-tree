package js

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/language"
)

func createTSBenchProject(b *testing.B, numModules, filesPerModule int) string {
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

	writeFile("package.json", `{"name": "bench-app", "version": "1.0.0"}`)
	writeFile("tsconfig.json", `{"compilerOptions": {"baseUrl": ".", "paths": {"@/*": ["src/*"]}}}`)

	// Shared leaf utilities.
	writeFile("src/shared/util.ts", `export const clamp = (v: number, lo: number, hi: number) => Math.max(lo, Math.min(hi, v))
export const formatId = (id: string) => id.trim().toLowerCase()
export interface SharedMeta { id: string; score: number }
`)

	var entryImports strings.Builder
	var entryUses strings.Builder

	for m := 0; m < numModules; m++ {
		var barrel strings.Builder
		for f := 0; f < filesPerModule; f++ {
			fnName := fmt.Sprintf("fn_%d_%d", m, f)
			var src strings.Builder
			src.WriteString("import { clamp, formatId, SharedMeta } from '@/shared/util'\n")
			if f > 0 {
				fmt.Fprintf(&src, "import { fn_%d_%d } from './file_%d'\n", m, f-1, f-1)
			}
			if m > 0 && f == 0 {
				fmt.Fprintf(&src, "import { fn_%d_0 } from '@/mod_%d'\n", m-1, m-1)
			}
			fmt.Fprintf(&src, `
export interface Payload_%d_%d extends SharedMeta {
  value: number
}

export function %s(p: Payload_%d_%d): number {
  const id = formatId(p.id)
  const v = clamp(p.value, 0, 100)
  return id.length + v
}
`, m, f, fnName, m, f)

			writeFile(fmt.Sprintf("src/mod_%d/file_%d.ts", m, f), src.String())
			fmt.Fprintf(&barrel, "export { %s } from './file_%d'\n", fnName, f)
		}
		writeFile(fmt.Sprintf("src/mod_%d/index.ts", m), barrel.String())
		fmt.Fprintf(&entryImports, "import { fn_%d_%d } from './mod_%d'\n", m, filesPerModule-1, m)
		fmt.Fprintf(&entryUses, "  fn_%d_%d,\n", m, filesPerModule-1)
	}

	writeFile("src/index.ts", entryImports.String()+"\nexport const handlers = {\n"+entryUses.String()+"}\n")
	return filepath.Join(root, "src/index.ts")
}

func BenchmarkLoadGraph(b *testing.B) {
	entry := createTSBenchProject(b, 10, 5) // 10 modules * 5 files + 10 barrels + shared + entry = 62 files
	lang, err := MakeJsLanguage(&Config{})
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
