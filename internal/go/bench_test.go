package golang

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/utils"
)

func BenchmarkParseFile(b *testing.B) {
	target, err := filepath.Abs(filepath.Join("..", "graph", "graph.go"))
	if err != nil {
		b.Fatal(err)
	}
	info, err := os.Stat(target)
	if err != nil {
		b.Fatal(err)
	}

	origPackagesInDir := PackagesInDir
	b.Cleanup(func() {
		PackagesInDir = origPackagesInDir
	})

	b.SetBytes(info.Size())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		PackagesInDir = utils.Cached1In1OutErr(_packagesInDir)
		b.StartTimer()

		f, err := _newFile(target)
		if err != nil {
			b.Fatal(err)
		}
		if f.AstFile == nil {
			b.Fatal("expected parsed AST")
		}
	}
}

func BenchmarkLoadGraph(b *testing.B) {
	entry, err := filepath.Abs(filepath.Join("..", "..", "main.go"))
	if err != nil {
		b.Fatal(err)
	}
	lang, err := NewLanguage(filepath.Dir(entry), &Config{})
	if err != nil {
		b.Fatal(err)
	}

	origNewFile := NewFile
	origPackagesInDir := PackagesInDir
	b.Cleanup(func() {
		NewFile = origNewFile
		PackagesInDir = origPackagesInDir
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		NewFile = utils.Cached1In1OutErr(_newFile)
		PackagesInDir = utils.Cached1In1OutErr(_packagesInDir)
		b.StartTimer()

		parser := language.NewParser(lang)
		g := graph.NewGraph[*language.FileInfo]()
		if err := g.Load([]string{entry}, parser, nil); err != nil {
			b.Fatal(err)
		}
		if len(g.AllNodes()) < 30 {
			b.Fatalf("expected at least 30 nodes, got %d", len(g.AllNodes()))
		}
	}
}
