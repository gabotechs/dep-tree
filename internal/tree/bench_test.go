package tree

import (
	"fmt"
	"testing"

	"github.com/gabotechs/dep-tree/internal/graph"
)

func makeTreeSpec(n int, withCycles bool) [][]int {
	spec := make([][]int, n)
	for i := 0; i < n; i++ {
		var deps []int
		for _, step := range []int{1, 3, 7} {
			if i+step < n {
				deps = append(deps, i+step)
			}
		}
		if withCycles && i > 0 && i%25 == 0 {
			deps = append(deps, i-5)
		}
		spec[i] = deps
	}
	return spec
}

func nodeDisplay(n *graph.Node[[]int]) string {
	return "src/mod_" + n.Id + ".ts"
}

func BenchmarkNewTree(b *testing.B) {
	for _, n := range []int{100, 500} {
		parser := &graph.TestParser{Spec: makeTreeSpec(n, true)}

		b.Run(fmt.Sprintf("Nodes_%d", n), func(b *testing.B) {
			b.ResetTimer()
			for b.Loop() {
				t, err := NewTree[[]int]([]string{"0"}, parser, nodeDisplay, nil)
				if err != nil {
					b.Fatal(err)
				}
				if len(t.Nodes) != n {
					b.Fatalf("expected %d nodes, got %d", n, len(t.Nodes))
				}
			}
		})
	}
}

func BenchmarkRender(b *testing.B) {
	parser := &graph.TestParser{Spec: makeTreeSpec(100, false)}
	t, err := NewTree[[]int]([]string{"0"}, parser, nodeDisplay, nil)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for b.Loop() {
		board, err := t.Render()
		if err != nil {
			b.Fatal(err)
		}
		if board == nil {
			b.Fatal("expected rendered board")
		}
	}
}

func BenchmarkRenderStructured(b *testing.B) {
	// Bounded-depth branching tree (1 + 4 + 16 + 64 = 85 nodes) with light
	// shared leaf edges so JSON expansion stays representative of real repos.
	const n = 85
	spec := make([][]int, n)
	for i := 0; i < 21; i++ {
		for k := 1; k <= 4; k++ {
			child := 4*i + k
			if child < n {
				spec[i] = append(spec[i], child)
			}
		}
	}
	parser := &graph.TestParser{Spec: spec}
	t, err := NewTree[[]int]([]string{"0"}, parser, nodeDisplay, nil)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for b.Loop() {
		out, err := t.RenderStructured()
		if err != nil {
			b.Fatal(err)
		}
		if len(out) == 0 {
			b.Fatal("expected structured output")
		}
	}
}
