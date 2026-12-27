package rust

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/rust/rust_grammar"
	"github.com/gabotechs/dep-tree/internal/utils"
)

func createRustBenchProject(b *testing.B, numModules, filesPerMod int) string {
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

	writeFile("Cargo.toml", `[package]
name = "bench_crate"
version = "0.1.0"
edition = "2021"
`)

	writeFile("src/shared.rs", `pub fn clamp(v: usize, hi: usize) -> usize {
    if v > hi { hi } else { v }
}

pub struct Meta {
    pub id: usize,
}
`)

	var libRs strings.Builder
	libRs.WriteString("pub mod shared;\n")

	for m := 0; m < numModules; m++ {
		fmt.Fprintf(&libRs, "pub mod mod_%d;\n", m)
		var modRs strings.Builder
		for f := 0; f < filesPerMod; f++ {
			fmt.Fprintf(&modRs, "pub mod item_%d;\n", f)
			fmt.Fprintf(&modRs, "pub use item_%d::run_%d_%d;\n", f, m, f)

			var src strings.Builder
			src.WriteString("use crate::shared::{clamp, Meta};\n")
			if f > 0 {
				fmt.Fprintf(&src, "use super::item_%d::run_%d_%d;\n", f-1, m, f-1)
			}
			if m > 0 && f == 0 {
				fmt.Fprintf(&src, "use crate::mod_%d::run_%d_0;\n", m-1, m-1)
			}
			fmt.Fprintf(&src, `
pub struct Worker_%d_%d {
    pub meta: Meta,
}

pub fn run_%d_%d(v: usize) -> usize {
    clamp(v + %d, 100)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn works() {
        let _ = run_%d_%d(1);
    }
}
`, m, f, m, f, f, m, f)

			writeFile(fmt.Sprintf("src/mod_%d/item_%d.rs", m, f), src.String())
		}
		writeFile(fmt.Sprintf("src/mod_%d/mod.rs", m), modRs.String())
	}

	writeFile("src/lib.rs", libRs.String())
	return filepath.Join(root, "src/lib.rs")
}

func resetRustCaches() {
	CachedRustFile = utils.Cached1In1OutErr(rust_grammar.Parse)
	MakeModTree = utils.Cached1In1OutErr(func(mainPath string) (*ModTree, error) {
		absMain, err := filepath.Abs(mainPath)
		if err != nil {
			return nil, err
		}
		index := make(map[string]*ModTree)
		tree, err := makeModTree(absMain, crate, nil, true, index)
		if err != nil {
			return nil, err
		}
		tree.pathIndex = index
		return tree, nil
	})
}

func BenchmarkLoadGraph(b *testing.B) {
	origCachedRustFile := CachedRustFile
	origMakeModTree := MakeModTree
	b.Cleanup(func() {
		CachedRustFile = origCachedRustFile
		MakeModTree = origMakeModTree
	})

	entry := createRustBenchProject(b, 8, 4) // 8 mods * 4 files + 8 mod.rs + shared.rs + lib.rs = 42 files
	lang, err := MakeRustLanguage(&Config{})
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		resetRustCaches()
		b.StartTimer()

		parser := language.NewParser(lang)
		g := graph.NewGraph[*language.FileInfo]()
		if err := g.Load([]string{entry}, parser, nil); err != nil {
			b.Fatal(err)
		}
		if len(g.AllNodes()) < 35 {
			b.Fatalf("expected at least 35 nodes, got %d", len(g.AllNodes()))
		}
	}
}
